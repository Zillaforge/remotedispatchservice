package job

import (
	cnt "RemoteDispatchService/constants"
	userCom "RemoteDispatchService/controllers/api/user/common"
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
	// GetJobByTaskInput ...
	GetJobByTaskInput struct {
		ID     string `json:"-"`
		TaskID string `json:"-"`
		_      struct{}
	}
	// GetJobByTaskOutput ...
	GetJobByTaskOutput userCom.JobInterface
)

// GetJobByTask ...
func GetJobByTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &GetJobByTaskInput{
			ID:     c.GetString(cnt.ParamJobID),
			TaskID: c.GetString(cnt.ParamTaskID),
		}
		output = (GetJobByTaskOutput)(&userCom.Job{})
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

	getJobInput := &pb.GetJobInput{
		ID:     input.ID,
		TaskID: input.TaskID,
	}
	getJobOutput, getJobErr := rds.GetJob(getJobInput, c)
	if getJobErr != nil {
		if e, ok := tkErr.IsError(getJobErr); ok {
			switch e.Code() {
			case cCnt.GRPCJobNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.UserAPIJobNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getJobInput),
		).Error(getJobErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}
	// 若 getJobOutput.IsDeleted == true 表示該筆 Job 已經被軟刪除
	if getJobOutput.IsDeleted {
		statusCode = http.StatusNotFound
		err = tkErr.New(cnt.UserAPIJobNotFoundErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(c, getJobOutput)
	utility.ResponseWithType(c, statusCode, output)
}
