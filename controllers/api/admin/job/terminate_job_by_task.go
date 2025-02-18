package job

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
	// TerminateJobByTaskInput ...
	TerminateJobByTaskInput struct {
		ID     string `json:"-"`
		TaskID string `json:"-"`
		_      struct{}
	}
	// TerminateJobByTaskOutput ...
	TerminateJobByTaskOutput struct {
		_ struct{}
	}
)

// TerminateJobByTask ...
func TerminateJobByTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &TerminateJobByTaskInput{
			ID:     c.GetString(cnt.ParamJobID),
			TaskID: c.GetString(cnt.ParamTaskID),
		}
		output = &TerminateJobByTaskOutput{}
		err    error

		statusCode int = http.StatusAccepted
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"error":      &err,
		"statusCode": &statusCode,
	})

	terminateJobInput := &pb.TerminateJobInput{
		ID:     input.ID,
		TaskID: input.TaskID,
	}
	if terminateJobErr := rds.TerminateJob(terminateJobInput, c); terminateJobErr != nil {
		if e, ok := tkErr.IsError(terminateJobErr); ok {
			switch e.Code() {
			case cCnt.GRPCJobStateCannotBeTerminateErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIJobStateCannotBeTerminateErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.TerminateJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", terminateJobInput),
		).Error(terminateJobErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	utility.ResponseWithType(c, statusCode, nil)
}
