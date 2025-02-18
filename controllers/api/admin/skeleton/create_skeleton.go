package skeleton

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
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
	CreateSkeletonInput struct {
		Name        string `json:"name" binding:"required"`
		Description string `json:"description" binding:"required"`
		Type        string `json:"type" binding:"required"`
		Source      string `json:"source" binding:"required"`
		Enable      bool   `json:"enable"`
		_           struct{}
	}

	CreateSkeletonOutput adminCom.SkeletonInterface
)

func CreateSkeleton(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &CreateSkeletonInput{}
		output = (CreateSkeletonOutput)(&adminCom.Skeleton{})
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

	createSkeletonInput := &pb.SkeletonInfo{
		Name:        input.Name,
		Description: input.Description,
		Type:        input.Type,
		Source:      input.Source,
		Enable:      input.Enable,
	}
	createSkeletonOutput, createSkeletonErr := rds.CreateSkeleton(createSkeletonInput, c)
	if createSkeletonErr != nil {
		if e, ok := tkErr.IsError(createSkeletonErr); ok {
			switch e.Code() {
			case cCnt.GRPCSkeletonTypeInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPISkeletonTypeInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.CreateSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createSkeletonInput),
		).Error(createSkeletonErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(createSkeletonOutput)
	utility.ResponseWithType(c, statusCode, output)
}
