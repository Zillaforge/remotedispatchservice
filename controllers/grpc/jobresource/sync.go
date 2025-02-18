package jobresource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
	fsm "RemoteDispatchService/modules/fsmhandler"
	jobResourceEvent "RemoteDispatchService/modules/fsmhandler/jobresource"
	"RemoteDispatchService/modules/msgqueue"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"

	msgCom "RemoteDispatchService/modules/msgqueue/common"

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
		JobResourceID string `json:"jobResourceId"`
	}
)

func (m *Method) SyncJobResource(ctx context.Context, input *pb.SyncJobResourceInput) (output *emptypb.Empty, err error) {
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

	getJobResourceInput := &pb.GetJobResourceInput{ID: input.ID}
	if _, err = rds.GetJobResource(getJobResourceInput, ctx); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "rds.GetJobResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("jobResource Id", input.ID),
		).Error(err.Error())
		return
	}

	// call the JobResourceFSM to check event
	can, err := fsm.JobResourceFSM.Can(ctx, input.ID, jobResourceEvent.SyncEvent)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "fsm.JobResourceFSM.Can(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("jobResource Id", input.ID),
			zap.Any("event", jobResourceEvent.SyncEvent),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}
	// the event can't exec
	if !can {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.String("jobResource Id", input.ID),
			zap.String("event", jobResourceEvent.SyncEvent),
		).Error("current state can't be sync")
		err = tkErr.New(cCnt.GRPCResourceStateCannotBeSyncErr)
		return
	}

	message := MessageBody{
		Method: "POST",
		Action: fmt.Sprintf("/job-resource/%s", input.ID),
		Body: Body{
			JobResourceID: input.ID,
		},
	}
	messageBody, _ := json.Marshal(message)

	queues := mviper.GetStringSlice("message_queue.event.queues")

	// call the JobResourceFSM to transfer state
	if err = fsm.JobResourceFSM.Event(ctx, input.ID, jobResourceEvent.SyncEvent); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "fsm.JobResourceFSM.Event(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("jobResource Id", input.ID),
			zap.Any("event", jobResourceEvent.SyncEvent),
		).Error(err.Error())
		err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
		return
	}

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
