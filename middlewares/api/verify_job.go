package api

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
	VerifyJobByTaskInput struct {
		ID     string
		TaskID string
		_      struct{}
	}
)

func VerifyJobByTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &VerifyJobByTaskInput{}
		err   error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"error":      &err,
		"statusCode": &statusCode,
	})

	input.ID = c.Param(cnt.ParamJobID)
	input.TaskID = c.GetString(cnt.ParamTaskID)
	getJobInput := &pb.GetJobInput{
		ID:     input.ID,
		TaskID: input.TaskID,
	}
	if _, getJobErr := rds.GetJob(getJobInput, c); getJobErr != nil {
		if e, ok := tkErr.IsError(getJobErr); ok {
			switch e.Code() {
			case cCnt.GRPCJobNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.MidJobNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
			zap.L().With(
				zap.String(cnt.Middleware, "rds.GetJob(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getJobInput),
			).Error(getJobErr.Error())
			statusCode = http.StatusInternalServerError
			err = tkErr.New(cnt.MidInternalServerErrorErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}
	c.Set(cnt.ParamJobID, input.ID)
	c.Next()
}
