package event

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/fsmhandler"
	resFSMMod "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/modules/msgqueue"
	"RemoteDispatchService/modules/resource"
	"RemoteDispatchService/utility"
	"encoding/json"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type DeleteResourceInput struct {
	Body ResourceBody `json:"body"`
	_    struct{}
}

/*
DeleteResource 刪除 Provider 端指定的檔案或目錄，
持續監控 Provider 刪除進度直到刪除完成後，再呼叫 DeleteResource gRPC 來刪除資料庫中的 Resource 紀錄

errors:
- 13030000(internal server error)
- 13030002(resource not found)
*/
func DeleteResource(c *msgqueue.Context) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)
	)
	ctx, f := tracer.StartWithContext(c, funcName)
	input := &DeleteResourceInput{}
	defer f(
		tracer.Attributes{
			"input": &input,
			"error": &err,
		},
	)

	// 從 MSG Queue 的 Message 中取得 Body 內容
	if unmarshalErr := json.Unmarshal(c.RawBody, input); unmarshalErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("data", string(c.RawBody)),
		).Error(unmarshalErr.Error())
		return tkErr.New(cnt.EventSenderMalformedInputErr).WithInner(unmarshalErr)
	}

	zap.L().With(
		zap.String("resource id", input.Body.ResourceID),
	).Info("received DeleteMessage from msg queue service")

	// 用 Resource ID 取得 Resource 資訊
	getResourceInput := &pb.GetResourceInput{
		ID: input.Body.ResourceID,
	}
	getResourceOutput, getResourceErr := rds.GetResource(getResourceInput, ctx)
	if getResourceErr != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			case cCnt.GRPCResourceNotFoundErrCode:
				return tkErr.New(cnt.EventResourceNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getResourceInput),
		).Error(getResourceErr.Error())
		return tkErr.New(cnt.EventInternalServerErr)
	}

	// call the ResourceFSM to check event
	can, err := fsmhandler.ResourceFSM.Can(ctx, getResourceOutput.ID, resFSMMod.RemoveEvent)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "fsmhandler.ResourceFSM.Can(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", getResourceOutput.ID),
			zap.Any("event", resFSMMod.RemoveEvent),
		).Error(err.Error())
		err = tkErr.New(cnt.EventInternalServerErr).WithInner(err)
		return
	}
	// current state can't be delete
	if !can {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", getResourceOutput.ID),
			zap.String("current state", getResourceOutput.Status),
			zap.String("event", resFSMMod.RemoveEvent),
		).Error("current state can't be remove")
		err = tkErr.New(cnt.EventResourceStateCannotBeRemoveErr)
		return
	}

	// 刪除 Provider 端的 Resource
	deleteInput := &resource.DeleteInput{
		ResourceID: getResourceOutput.ID,
		ProjectID:  getResourceOutput.ProjectID,
		Provider:   getResourceOutput.Provider,
		Type:       getResourceOutput.Type,
	}
	if deleteErr := resource.Delete(ctx, deleteInput); deleteErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "resource.Delete(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(deleteErr.Error())
		// 切換 FSM 狀態 -> failed
		if eventErr := fsmhandler.ResourceFSM.Event(c, deleteInput.ResourceID, resFSMMod.ErrorEvent, fsmhandler.ErrMessage(deleteErr.Error())); eventErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "fsmhandler.ResourceFSM.Event(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("id", deleteInput.ResourceID),
				zap.String("event", resFSMMod.ErrorEvent),
			).Error(eventErr.Error())
			return tkErr.New(cnt.EventInternalServerErr)
		}
		return tkErr.New(cnt.EventInternalServerErr)
	}
	return nil
}
