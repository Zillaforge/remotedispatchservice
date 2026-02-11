package skeleton

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
	"RemoteDispatchService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// UpdateSkeletonInput ...
	UpdateSkeletonInput struct {
		ID          string `json:"-"`
		Description string `json:"description"`
		Source      string `json:"source"`
		Enable      *bool  `json:"enable"`
		_           struct{}
	}
	// UpdateSkeletonOutput ...
	UpdateSkeletonOutput adminCom.SkeletonInterface
)

// UpdateSkeleton ...
func UpdateSkeleton(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &UpdateSkeletonInput{
			ID: c.GetString(cnt.ParamSkeletonID),
		}
		output = (UpdateSkeletonOutput)(&adminCom.Skeleton{})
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

	updateSkeletonInput := &pb.UpdateSkeletonInput{
		ID:          input.ID,
		Description: input.Description,
		Source:      input.Source,
		Enable:      input.Enable,
	}
	updateSkeletonOutput, updateSkeletonErr := rds.UpdateSkeleton(updateSkeletonInput, c)
	if updateSkeletonErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.UpdateSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", updateSkeletonInput),
		).Error(updateSkeletonErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(updateSkeletonOutput)
	utility.ResponseWithType(c, statusCode, output)
}
