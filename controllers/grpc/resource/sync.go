package resource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
	fsm "RemoteDispatchService/modules/fsmhandler"
	resourceEvent "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/modules/msgqueue"
	msgCom "RemoteDispatchService/modules/msgqueue/common"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	MessageBody struct {
		Method string `json:"method"`
		Action string `json:"action"`
		Body   Body   `json:"body"`
	}
	Body struct {
		ResourceID string `json:"resourceId"`
	}
)

/*
SyncResource 在發送 Resource 搬移訊息至 RMQ Service 前，
檢查當前 Resource 使用狀態，若使用中則回傳錯誤訊息。

errors:
- 14000000(internal server error)
- 14010003(resource not found)
*/
func (m *Method) SyncResource(ctx context.Context, input *pb.SyncResourceInput) (output *emptypb.Empty, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":  &input,
			"output": &output,
			"error":  &err,
		},
	)
	output = grpc.EmptyPb

	// check the Resource is being usage
	listUsageInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
		Where:  []string{fmt.Sprintf("resource-id=%s", input.ID)},
	}
	listUsageOutput, err := rds.ListJobResourceUsages(listUsageInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "rds.ListJobResourceUsages(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", input.ID),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	if listUsageOutput.Count > 0 {
		err = tkErr.New(cCnt.GRPCResourceStateCannotBeSyncErr)
		zap.L().With(
			zap.String(cnt.GRPC, "resource being used cannot be synced"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", input.ID),
		).Warn(err.Error())
		return
	}

	// call the ResourceFSM to check event
	can, canErr := fsm.ResourceFSM.Can(ctx, input.ID, resourceEvent.SyncEvent)
	if canErr != nil {
		if e, ok := tkErr.IsError(canErr); ok {
			switch e.Code() {
			case cnt.ResourceModuleResourceNotFoundErrCode:
				return &emptypb.Empty{}, tkErr.New(cCnt.GRPCResourceNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "fsm.ResourceFSM.Can(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", input.ID),
			zap.Any("event", resourceEvent.SyncEvent),
		).Error(canErr.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	// the event can't exec
	if !can {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", input.ID),
			zap.String("event", resourceEvent.SyncEvent),
		).Error("current state can't be sync")
		err = tkErr.New(cCnt.GRPCResourceStateCannotBeSyncErr)
		return
	}

	// call the ResourceFSM to transfer state
	if err = fsm.ResourceFSM.Event(ctx, input.ID, resourceEvent.SyncEvent); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "fsm.ResourceFSM.Event(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", input.ID),
			zap.Any("event", resourceEvent.SyncEvent),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}

	message := MessageBody{
		Method: "POST",
		Action: fmt.Sprintf("/resources/%s", input.ID),
		Body: Body{
			ResourceID: input.ID,
		},
	}
	messageBody, _ := json.Marshal(message)

	queues := mviper.GetStringSlice("message_queue.event.queues")

	publishInput := &msgCom.SendMessageInput{
		Exchange: cnt.QueueExchange,
		// 從中隨機挑選一個
		QueueName: queues[rand.Intn(len(queues))],
		Body:      messageBody,
	}
	// send the message to rmq
	if _, err = msgqueue.Use().SendMessage(ctx, publishInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "msgqueue.Use().SendMessage(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("publishInput", publishInput),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	return
}
