package task

import (
	cnt "RemoteDispatchService/constants"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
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
	// GetTaskInput ...
	GetTaskInput struct {
		ID string `json:"-"`
	}
	// GetTaskOutput ...
	GetTaskOutput adminCom.TaskInterface
)

// GetTask ...
func GetTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &GetTaskInput{
			ID: c.GetString(cnt.ParamTaskID),
		}
		output = (GetTaskOutput)(&adminCom.Task{})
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

	getTaskInput := &pb.GetTaskInput{
		ID: input.ID,
	}
	getTaskOutput, getTaskErr := rds.GetTask(getTaskInput, c)
	if getTaskErr != nil {
		if e, ok := tkErr.IsError(getTaskErr); ok {
			switch e.Code() {
			case cCnt.GRPCTaskNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.AdminAPITaskNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getTaskInput),
		).Error(getTaskErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(c, getTaskOutput)
	utility.ResponseWithType(c, statusCode, output)
}
