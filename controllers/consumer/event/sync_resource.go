package event

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/fsmhandler"
	resFSMMod "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/modules/msgqueue"
	resMod "RemoteDispatchService/modules/resource"
	"RemoteDispatchService/utility"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type SyncResourceInput struct {
	Body ResourceBody `json:"body"`
	_    struct{}
}
type ResourceBody struct {
	ResourceID string `json:"resourceId"`
	_          struct{}
}

func SyncResource(c *msgqueue.Context) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)
	)

	ctx, f := tracer.StartWithContext(c, funcName)
	input := &SyncResourceInput{}
	defer f(
		tracer.Attributes{
			"input": &input,
			"error": &err,
		},
	)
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
	).Info("received SyncMessage from msg queue service")

	// 用 Resource ID 取得 Resource 資訊
	getResourceInput := &pb.GetResourceInput{
		ID: input.Body.ResourceID,
	}
	getResourceOutput, getResourceErr := rds.GetResource(getResourceInput, ctx)
	if getResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getResourceInput),
		).Error(getResourceErr.Error())
		return tkErr.New(cnt.EventInternalServerErr)
	}

	// call the ResourceFSM to check event
	can, err := fsmhandler.ResourceFSM.Can(ctx, getResourceOutput.ID, resFSMMod.MigrateEvent)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "fsm.ResourceFSM.Can(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", getResourceOutput.ID),
			zap.Any("event", resFSMMod.SyncEvent),
		).Error(err.Error())
		err = tkErr.New(cnt.EventInternalServerErr).WithInner(err)
		return
	}
	// current state can't be migrate
	if !can {
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", getResourceOutput.ID),
			zap.String("current state", getResourceOutput.Status),
			zap.String("event", resFSMMod.MigrateEvent),
		).Error("current state can't be migrate")
		err = tkErr.New(cnt.EventResourceStateCannotBeMigrateErr)
		return
	}

	migrateInput := &resMod.MigrateInput{
		Name:       fmt.Sprintf("%s_to_%s", getResourceOutput.Scheme, getResourceOutput.Provider),
		Namespace:  getResourceOutput.Namespace,
		ResourceID: getResourceOutput.ID,
		ProjectID:  getResourceOutput.ProjectID,
		URI:        getResourceOutput.URI,
	}

	if migrateErr := resMod.Migrate(ctx, migrateInput); migrateErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "resMod.Migrate(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", migrateInput),
		).Error(migrateErr.Error())
		// 切換 FSM 狀態 -> failed
		if eventErr := fsmhandler.ResourceFSM.Event(c, migrateInput.ResourceID, resFSMMod.ErrorEvent, fsmhandler.ErrMessage(migrateErr.Error())); eventErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "fsmhandler.ResourceFSM.Event(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("id", migrateInput.ResourceID),
				zap.String("event", resFSMMod.ErrorEvent),
			).Error(eventErr.Error())
			return tkErr.New(cnt.EventInternalServerErr)
		}
		return tkErr.New(cnt.EventInternalServerErr)
	}
	return nil
}
