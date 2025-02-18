package api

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
	VerifyFlavorInput struct {
		ID string
		_  struct{}
	}
)

func VerifyFlavor(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &VerifyFlavorInput{}
		err   error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"error":      &err,
		"statusCode": &statusCode,
	})

	input.ID = c.Param(cnt.ParamFlavorID)

	getFlavorInput := &pb.GetFlavorInput{
		ID: input.ID,
	}
	if _, getFlavorErr := rds.GetFlavor(getFlavorInput, c); getFlavorErr != nil {
		if e, ok := tkErr.IsError(getFlavorErr); ok {
			switch e.Code() {
			case cCnt.GRPCFlavorNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.MidFlavorNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
			zap.L().With(
				zap.String(cnt.Middleware, "rds.GetFlavor()"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getFlavorInput),
			).Error(getFlavorErr.Error())
			statusCode = http.StatusInternalServerError
			err = tkErr.New(cnt.MidInternalServerErrorErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}
	c.Set(cnt.ParamFlavorID, input.ID)
	c.Next()
}
