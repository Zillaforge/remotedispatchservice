package api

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
