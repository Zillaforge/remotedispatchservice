package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	userCom "RemoteDispatchService/controllers/api/user/common"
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
	// UpdateResourceInput ...
	UpdateResourceInput struct {
		ID          string  `json:"-"`
		Description string  `json:"description"`
		ExpiredAt   *string `json:"expiredAt" binding:"timeformat=rfc3339,timeafter"`
	}
	// UpdateResourceOutput ...
	UpdateResourceOutput userCom.ResourceInterface
)

// UpdateResource ...
func UpdateResource(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &UpdateResourceInput{
			ID: c.GetString(cnt.ParamResourceID),
		}
		output = (UpdateResourceOutput)(&userCom.Resource{})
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

	if shouldBindJSONErr := c.ShouldBindJSON(input); shouldBindJSONErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindJSON(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindJSONErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindJSONErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	updateResourceInput := &pb.UpdateResourceInput{
		ID:          input.ID,
		Description: input.Description,
		ExpiredAt:   input.ExpiredAt,
	}
	updateResourceOutput, updateResourceErr := rds.UpdateResource(updateResourceInput, c)
	if updateResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.UpdateResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", updateResourceInput),
		).Error(updateResourceErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(c, updateResourceOutput)
	utility.ResponseWithType(c, statusCode, output)
}
