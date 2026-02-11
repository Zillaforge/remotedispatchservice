package resource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/fsmhandler"
	resFSMMod "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// DeleteResourceInput ...
	DeleteResourceInput struct {
		ID string `json:"-"`
		_  struct{}
	}
	// DeleteResourceOutput ...
	DeleteResourceOutput struct {
		_ struct{}
	}
)

// DeleteResource ...
func DeleteResource(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &DeleteResourceInput{
			ID: c.GetString(cnt.ParamResourceID),
		}
		output = &DeleteResourceOutput{}
		err    error

		statusCode int = http.StatusNoContent
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"error":      &err,
		"statusCode": &statusCode,
	})

	// 呼叫 DeleteResource gRPC
	deleteResourceTaskInput := &pb.DeleteResourceInput{
		ID: input.ID,
	}
	if deleteResourceTaskErr := rds.DeleteResource(deleteResourceTaskInput, c); deleteResourceTaskErr != nil {
		if e, ok := tkErr.IsError(deleteResourceTaskErr); ok {
			switch e.Code() {
			case cCnt.GRPCResourceNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceAlreadyInUseErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceAlreadyInUseErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceIsMigratingErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceIsMigratingErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceIsQueueingErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceIsQueueingErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.DeleteResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteResourceTaskInput),
		).Error(deleteResourceTaskErr.Error())

		// 切換 FSM 狀態(deleting -> failed)
		if eventErr := fsmhandler.ResourceFSM.Event(c, input.ID, resFSMMod.ErrorEvent, fsmhandler.ErrMessage(deleteResourceTaskErr.Error())); eventErr != nil {
			zap.L().With(
				zap.String(cnt.Controller, "fsmhandler.ResourceFSM.Event(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.String("id", input.ID),
				zap.String("event", resFSMMod.ErrorEvent),
			).Error(eventErr.Error())
			statusCode = http.StatusInternalServerError
			err = tkErr.New(cnt.ControllerInternalServerErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}

		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	utility.ResponseWithType(c, statusCode, nil)
}
