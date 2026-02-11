package task

import (
	cnt "RemoteDispatchService/constants"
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
	// DeleteTaskInput ...
	DeleteTaskInput struct {
		ID string `json:"-"`
		_  struct{}
	}
	// DeleteTaskOutput ...
	DeleteTaskOutput struct {
		_ struct{}
	}
)

// DeleteTask ...
func DeleteTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &DeleteTaskInput{
			ID: c.GetString(cnt.ParamTaskID),
		}
		output = &DeleteTaskOutput{}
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

	deleteTaskInput := &pb.DeleteTaskInput{
		ID: input.ID,
	}
	if deleteTaskErr := rds.DeleteTask(deleteTaskInput, c); deleteTaskErr != nil {
		if e, ok := tkErr.IsError(deleteTaskErr); ok {
			switch e.Code() {
			case cCnt.GRPCJobYouMustDeleteJobFirstErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIJobYouMustDeleteAllOfJobsFirstErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCJobCalculationIsNotYetCompleteErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIYouMustWaitAllOfJobsCalculationCompleteErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.DeleteTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteTaskInput),
		).Error(deleteTaskErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	utility.ResponseWithType(c, statusCode, nil)
}
