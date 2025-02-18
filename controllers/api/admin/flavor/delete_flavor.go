package flavor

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
	// DeleteFlavorInput ...
	DeleteFlavorInput struct {
		ID string `json:"-"`
	}
	// DeleteFlavorOutput ...
	DeleteFlavorOutput struct {
		_ struct{}
	}
)

// DeleteFlavor ...
func DeleteFlavor(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &DeleteFlavorInput{
			ID: c.GetString(cnt.ParamFlavorID),
		}
		output = &DeleteFlavorOutput{}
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

	deleteFlavorInput := &pb.DeleteFlavorInput{
		ID: input.ID,
	}
	if deleteFlavorErr := rds.DeleteFlavor(deleteFlavorInput, c); deleteFlavorErr != nil {
		if e, ok := tkErr.IsError(deleteFlavorErr); ok {
			switch e.Code() {
			case cCnt.GRPCFlavorAlreadyInUseErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIFlavorAlreadyInUseErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.DeleteFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteFlavorInput),
		).Error(deleteFlavorErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	utility.ResponseWithType(c, statusCode, nil)
}
