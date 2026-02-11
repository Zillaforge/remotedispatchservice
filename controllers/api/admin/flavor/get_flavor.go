package flavor

import (
	cnt "RemoteDispatchService/constants"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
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
	// GetFlavorInput ...
	GetFlavorInput struct {
		ID string `json:"-"`
	}
	// GetFlavorOutput ...
	GetFlavorOutput adminCom.FlavorInterface
)

// GetFlavor ...
func GetFlavor(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &GetFlavorInput{
			ID: c.GetString(cnt.ParamFlavorID),
		}
		output = (GetFlavorOutput)(&adminCom.Flavor{})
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

	getFlavorInput := &pb.GetFlavorInput{
		ID: input.ID,
	}
	getFlavorOutput, getFlavorErr := rds.GetFlavor(getFlavorInput, c)
	if getFlavorErr != nil {
		if e, ok := tkErr.IsError(getFlavorErr); ok {
			switch e.Code() {
			case cCnt.GRPCFlavorNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIFlavorNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getFlavorInput),
		).Error(getFlavorErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(getFlavorOutput)
	utility.ResponseWithType(c, statusCode, output)
}
