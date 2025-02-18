package job

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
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
		ID     string `json:"id" form:"-"`
		TaskID string `json:"taskId" form:"-"`
		// 若 HardDelete 為 true，則表示強刪除 Job
		HardDelete bool `json:"hardDelete" form:"hardDelete"`
		_          struct{}
	}
	// DeleteJobByTaskOutput ...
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

	if shouldBindQueryErr := c.ShouldBindQuery(input); shouldBindQueryErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindQuery(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindQueryErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindQueryErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	deleteJobInput := &pb.DeleteJobInput{
		ID:         input.ID,
		TaskID:     input.TaskID,
		HardDelete: input.HardDelete,
	}
	if deleteJobErr := rds.DeleteJob(deleteJobInput, c); deleteJobErr != nil {
		if e, ok := tkErr.IsError(deleteJobErr); ok {
			switch e.Code() {
			case cCnt.GRPCJobNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.AdminAPIJobNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCJobYouMustDeleteJobFirstErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIYouMustDeleteJobFirstErr, e.GetString("id"))
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCJobPricingInProgressErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIPricingInProgressErr, e.GetString("id"))
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCJobResourceCannotBeDeletedErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIJobResourceIsMigratingErr, e.GetString("id"))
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
