package resource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	SyncResourceInput struct {
		ID string `json:"-"`
		_  struct{}
	}
)

// SyncResource ...
func SyncResource(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &SyncResourceInput{
			ID: c.GetString(cnt.ParamResourceID),
		}
		err error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"error":      &err,
		"statusCode": &statusCode,
	})

	syncResourceInput := &pb.SyncResourceInput{
		ID: input.ID,
	}
	if syncResourceErr := rds.SyncResource(syncResourceInput, c); syncResourceErr != nil {
		if e, ok := tkErr.IsError(syncResourceErr); ok {
			switch e.Code() {
			case cCnt.GRPCResourceNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIResourceNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceStateCannotBeSyncErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIResourceStateCannotBeSyncErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.SyncResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", syncResourceInput),
		).Error(syncResourceErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}
	utility.ResponseWithType(c, statusCode, nil)
}
