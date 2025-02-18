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
	VerifySkeletonInput struct {
		ID string
		_  struct{}
	}
)

func VerifySkeleton(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &VerifySkeletonInput{}
		err   error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"error":      &err,
		"statusCode": &statusCode,
	})

	input.ID = c.Param(cnt.ParamSkeletonID)

	getSkeletonInput := &pb.GetSkeletonInput{
		ID: input.ID,
	}
	if _, getSkeletonErr := rds.GetSkeleton(getSkeletonInput, c); getSkeletonErr != nil {
		if e, ok := tkErr.IsError(getSkeletonErr); ok {
			switch e.Code() {
			case cCnt.GRPCSkeletonNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.MidSkeletonNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
			zap.L().With(
				zap.String(cnt.Middleware, "rds.GetSkeleton()"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getSkeletonInput),
			).Error(getSkeletonErr.Error())
			statusCode = http.StatusInternalServerError
			err = tkErr.New(cnt.MidInternalServerErrorErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}
	c.Set(cnt.ParamSkeletonID, input.ID)
	c.Next()
}
