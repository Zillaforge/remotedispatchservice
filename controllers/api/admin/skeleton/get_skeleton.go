package skeleton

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
	// GetSkeletonInput ...
	GetSkeletonInput struct {
		ID string `json:"-"`
		_  struct{}
	}
	// GetSkeletonOutput ...
	GetSkeletonOutput adminCom.SkeletonInterface
)

// GetSkeleton ...
func GetSkeleton(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &GetSkeletonInput{
			ID: c.GetString(cnt.ParamSkeletonID),
		}
		output = (GetSkeletonOutput)(&adminCom.Skeleton{})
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

	getSkeletonInput := &pb.GetSkeletonInput{
		ID: input.ID,
	}
	getSkeletonOutput, getSkeletonErr := rds.GetSkeleton(getSkeletonInput, c)
	if getSkeletonErr != nil {
		if e, ok := tkErr.IsError(getSkeletonErr); ok {
			switch e.Code() {
			case cCnt.GRPCSkeletonNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPISkeletonNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getSkeletonInput),
		).Error(getSkeletonErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(getSkeletonOutput)
	utility.ResponseWithType(c, statusCode, output)
}
