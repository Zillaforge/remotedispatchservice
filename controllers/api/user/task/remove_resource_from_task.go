package task

import (
	cnt "RemoteDispatchService/constants"

	"RemoteDispatchService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// RemoveResourceFromTaskInput ...
	RemoveResourceFromTaskInput struct {
		TaskID     string
		ResourceID string
		_          struct{}
	}

	// RemoveResourceFromTaskOutput ...
	RemoveResourceFromTaskOutput struct {
		_ struct{}
	}
)

// RemoveResourceFromTask ...
func RemoveResourceFromTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &RemoveResourceFromTaskInput{
			TaskID:     c.GetString(cnt.ParamTaskID),
			ResourceID: c.GetString(cnt.ParamResourceID),
		}
		output = &RemoveResourceFromTaskOutput{}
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

	removeResourcesFromTaskInput := &pb.RemoveResourceFromTaskInput{
		TaskID:     input.TaskID,
		ResourceID: input.ResourceID,
	}
	if removeResourceFromTaskErr := rds.RemoveResourceFromTask(removeResourcesFromTaskInput, c); removeResourceFromTaskErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.RemoveResourceFromTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", removeResourcesFromTaskInput),
		).Error(removeResourceFromTaskErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}
	utility.ResponseWithType(c, statusCode, nil)
}
