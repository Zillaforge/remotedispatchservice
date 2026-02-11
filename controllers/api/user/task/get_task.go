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
	// GetTaskInput ...
	GetTaskInput struct {
		ID string `json:"-"`
	}
	// GetTaskOutput ...
	GetTaskOutput userCom.TaskDetailInterface
)

// GetTask ...
func GetTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &GetTaskInput{
			ID: c.GetString(cnt.ParamTaskID),
		}
		output = (GetTaskOutput)(&userCom.TaskDetail{})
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

	getTaskDetailInput := &pb.GetTaskInput{
		ID: input.ID,
	}
	getTaskDetailOutput, getTaskDetailErr := rds.GetTaskDetail(getTaskDetailInput, c)
	if getTaskDetailErr != nil {
		if e, ok := tkErr.IsError(getTaskDetailErr); ok {
			switch e.Code() {
			case cCnt.GRPCTaskNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.UserAPITaskNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getTaskDetailInput),
		).Error(getTaskDetailErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(c, getTaskDetailOutput)
	utility.ResponseWithType(c, statusCode, output)
}
