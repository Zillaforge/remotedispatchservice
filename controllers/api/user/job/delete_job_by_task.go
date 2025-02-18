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
	// DeleteJobByTaskInput ...
	DeleteJobByTaskInput struct {
		ID     string `json:"-"`
		TaskID string `json:"-"`
		_      struct{}
	}
	DeleteJobByTaskOutput struct {
		_ struct{}
	}
)

// DeleteJobByTask ...
func DeleteJobByTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &DeleteJobByTaskInput{
			ID:     c.GetString(cnt.ParamJobID),
			TaskID: c.GetString(cnt.ParamTaskID),
		}
		output = &DeleteJobByTaskOutput{}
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

	deleteJobInput := &pb.DeleteJobInput{
		ID:     input.ID,
		TaskID: input.TaskID,
	}
	if deleteJobErr := rds.DeleteJob(deleteJobInput, c); deleteJobErr != nil {
		if e, ok := tkErr.IsError(deleteJobErr); ok {
			switch e.Code() {
			case cCnt.GRPCJobNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.UserAPIJobNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCJobCannotBeDeletedErrCode, cCnt.GRPCJobResourceCannotBeDeletedErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIJobCannotBeDeletedErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.DeleteJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteJobInput),
		).Error(deleteJobErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	utility.ResponseWithType(c, statusCode, nil)
}
