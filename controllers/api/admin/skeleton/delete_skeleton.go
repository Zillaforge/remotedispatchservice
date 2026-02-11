package skeleton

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
	// DeleteSkeletonInput ...
	DeleteSkeletonInput struct {
		ID string `json:"-"`
		_  struct{}
	}
	// DeleteSkeletonOutput ...
	DeleteSkeletonOutput struct {
		_ struct{}
	}
)

// DeleteSkeleton ...
func DeleteSkeleton(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &DeleteSkeletonInput{
			ID: c.GetString(cnt.ParamSkeletonID),
		}
		output = &DeleteSkeletonOutput{}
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

	deleteSkeletonInput := &pb.DeleteSkeletonInput{
		ID: input.ID,
	}
	if deleteSkeletonErr := rds.DeleteSkeleton(deleteSkeletonInput, c); deleteSkeletonErr != nil {
		if e, ok := tkErr.IsError(deleteSkeletonErr); ok {
			switch e.Code() {
			case cCnt.GRPCSkeletonAlreadyInUseErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPISkeletonAlreadyInUseErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.DeleteSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteSkeletonInput),
		).Error(deleteSkeletonErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	utility.ResponseWithType(c, statusCode, nil)
}
