package flavor

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
	"RemoteDispatchService/utility"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	// UpdateFlavorInput ...
	UpdateFlavorInput struct {
		ID       string                 `json:"-"`
		Metadata map[string]interface{} `json:"metadata" binding:"required"`
		_        struct{}
	}

	// UpdateFlavorOutput ...
	UpdateFlavorOutput adminCom.FlavorInterface
)

// UpdateFlavor ...
func UpdateFlavor(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &UpdateFlavorInput{
			ID: c.GetString(cnt.ParamFlavorID),
		}
		output = (UpdateFlavorOutput)(&adminCom.Flavor{})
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

	metaByte, marshalErr := json.Marshal(input.Metadata)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input.Metadata),
		).Error(marshalErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	updateFlavorInput := &pb.UpdateFlavorInput{
		ID:       input.ID,
		MetaData: metaByte,
	}
	updateFlavorOutput, updateFlavorErr := rds.UpdateFlavor(updateFlavorInput, c)
	if updateFlavorErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.UpdateFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", updateFlavorInput),
		).Error(updateFlavorErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(updateFlavorOutput)
	utility.ResponseWithType(c, statusCode, output)
}
