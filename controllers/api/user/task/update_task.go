package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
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
	// UpdateTaskInput ...
	UpdateTaskInput struct {
		ID               string   `json:"-"`
		Command          string   `json:"command"`
		Description      *string  `json:"description"`
		Environments     []string `json:"environments"`
		OutputMountPaths []string `json:"outputMountPaths"`
		Webhook          string   `json:"webhook"`
		_                struct{}
	}
	// UpdateTaskOutput ...
	UpdateTaskOutput userCom.TaskInterface
)

// UpdateTask ...
func UpdateTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &UpdateTaskInput{
			ID: c.GetString(cnt.ParamTaskID),
		}
		output = (UpdateTaskOutput)(&userCom.Task{})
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

	if shouldBindJSON := c.ShouldBindJSON(input); shouldBindJSON != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindJSON(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindJSON.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindJSON)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	updateTaskInput := &pb.UpdateTaskInput{
		ID:               input.ID,
		Command:          input.Command,
		Description:      input.Description,
		Environments:     input.Environments,
		OutputMountPaths: input.OutputMountPaths,
		Webhook:          input.Webhook,
	}
	if input.Environments != nil && len(input.Environments) == 0 {
		updateTaskInput.Environments = []string{"SLURM_GET_USER_ENV=1"}
	}

	updateTaskOutput, updateTaskErr := rds.UpdateTask(updateTaskInput, c)
	if updateTaskErr != nil {
		if e, ok := tkErr.IsError(updateTaskErr); ok {
			switch e.Code() {
			case cCnt.GRPCTaskOutputMountPathsNeedAbsolutePathErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPITaskOutputMountPathsNeedAbsolutePathErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.UpdateTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", updateTaskInput),
		).Error(updateTaskErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(c, updateTaskOutput)
	utility.ResponseWithType(c, statusCode, output)
}
