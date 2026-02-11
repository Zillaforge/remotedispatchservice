package task

import (
	cnt "RemoteDispatchService/constants"
	userCom "RemoteDispatchService/controllers/api/user/common"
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
	// SyncResourceInput ...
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
		output = (CreateResourceOutput)(&userCom.Resource{})
		err    error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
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
				err = tkErr.New(cnt.UserAPIResourceNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceStateCannotBeSyncErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceStateCannotBeSyncErr)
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
