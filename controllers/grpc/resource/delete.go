package resource

import (
	cnt "RemoteDispatchService/constants"
	fsm "RemoteDispatchService/modules/fsmhandler"
	resourceEvent "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/modules/msgqueue"
	msgCom "RemoteDispatchService/modules/msgqueue/common"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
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

/*
DeleteResource 分成三種情境。
第一種 Resource 尚未搬移，則狀態為 pending 或是 deleting 時，僅會刪除資料庫中的紀錄。
第二種情況是已經搬移後，不論狀態是 finished 或是 failed，都會將資料庫的紀錄刪除並且刪除 Provider 端的檔案(目錄)。
第三種情況是狀態為 migrating 時，不允許操作刪除行為，因此會回傳錯誤訊息。

errors:
- 14000000(internal server error)
- 14010003(resource not found)
- 14010004(resource already in use)
- 14010008(resource is migrating, it could not be deleted)
*/
func (m *Method) DeleteResource(ctx context.Context, input *pb.DeleteResourceInput) (output *emptypb.Empty, err error) {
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
		err = tkErr.New(cCnt.GRPCResourceAlreadyInUseErr)
		zap.L().With(
			zap.String(cnt.GRPC, "resource being used cannot be delete"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", input.ID),
		).Warn(err.Error())
		return
	}

	current, currentErr := fsm.ResourceFSM.Current(ctx, input.ID)
	if currentErr != nil {
		if e, ok := tkErr.IsError(currentErr); ok {
			switch e.Code() {
			case cnt.ResourceModuleResourceNotFoundErrCode:
				return &emptypb.Empty{}, tkErr.New(cCnt.GRPCResourceNotFoundErr)
			}
		}
	}
	switch current {
	case resourceEvent.PendingState, resourceEvent.DeletingState:
		// 若當前狀態是 pending/deleting 則僅需清理資料庫即可

		// 刪除資料庫內 Resource 紀錄
		deleteInput := &common.DeleteResourceInput{
			ResourceWhere: common.ResourceWhere{
				ID: &input.ID,
			},
		}
		if deleteResource := storages.Use().DeleteResource(ctx, deleteInput); deleteResource != nil {
			if e, ok := tkErr.IsError(deleteResource); ok {
				switch e.Code() {
				case cnt.StorageResourceInUseErrCode:
					return &emptypb.Empty{}, tkErr.New(cCnt.GRPCResourceAlreadyInUseErr)
				}
			}
			zap.L().With(
				zap.String(cnt.GRPC, "storages.Use().DeleteResource(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", deleteInput),
			).Error(deleteResource.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}
	case resourceEvent.MigratingState:
		// 若當前狀態是 migrating 則回傳錯誤訊息
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCResourceIsMigratingErr)
	case resourceEvent.QueuingState:
		// 若當前狀態是 queuing 則回傳錯誤訊息
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCResourceIsQueueingErr)
	default:
		// 其餘狀態皆需要發送 DeleteResource 至 MSG Queue 刪除 Provider 端的檔案(目錄)

		// 將 Resource 的 Status 由 finished 或 failed 更改為 queuing
		// 否則若 Migrator 收到 Resource 的狀態為非 queuing 會發生無法刪除的問題
		// call the ResourceFSM to transfer state
		if err = fsm.ResourceFSM.Event(ctx, input.ID, resourceEvent.DeleteEvent); err != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "fsm.ResourceFSM.Event(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("resourceId", input.ID),
				zap.Any("event", resourceEvent.DeleteEvent),
			).Error(err.Error())
			err = tkErr.New(cCnt.GRPCInternalServerErr).WithInner(err)
			return
		}

		// 發送 DeleteResource 至 RMQ Service
		message := MessageBody{
			Method: "Delete",
			Action: fmt.Sprintf("/resources/%s", input.ID),
			Body: Body{
				ResourceID: input.ID,
			},
		}
		messageBody, marshalErr := json.Marshal(message)
		if marshalErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "json.Marshal(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("v", message),
			).Error(marshalErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr).WithInner(marshalErr)
		}
		queues := mviper.GetStringSlice("message_queue.event.queues")
		publishInput := &msgCom.SendMessageInput{
			Exchange:  cnt.QueueExchange,
			QueueName: queues[rand.Intn(len(queues))],
			Body:      messageBody,
		}
		if _, sendMessageErr := msgqueue.Use().SendMessage(ctx, publishInput); sendMessageErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "msgqueue.Use().SendMessage(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("publishInput", publishInput),
			).Error(sendMessageErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}
	}
	return &emptypb.Empty{}, nil
}
