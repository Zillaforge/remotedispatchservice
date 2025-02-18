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
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	CreateFlavorInput struct {
		Name     string                 `json:"name" binding:"required"`
		Metadata map[string]interface{} `json:"metadata" binding:"required"`
		Provider string                 `json:"provider" binding:"required"`
	}
	CreateFlavorOutput adminCom.FlavorInterface
)

func CreateFlavor(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &CreateFlavorInput{}
		output = (CreateFlavorOutput)(&adminCom.Flavor{})
		err    error

		statusCode int = http.StatusCreated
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

	createFlavorInput := &pb.FlavorInfo{
		Name:     input.Name,
		MetaData: metaByte,
		Provider: input.Provider,
	}
	createFlavorOutput, createFlavorErr := rds.CreateFlavor(createFlavorInput, c)
	if createFlavorErr != nil {
		if e, ok := tkErr.IsError(createFlavorErr); ok {
			switch e.Code() {
			case cCnt.GRPCFlavorProviderInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIFlavorProviderInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.CreateFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createFlavorInput),
		).Error(createFlavorErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(createFlavorOutput)
	utility.ResponseWithType(c, statusCode, output)
}
