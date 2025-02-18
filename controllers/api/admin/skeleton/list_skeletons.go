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
	// ListSkeletonsInput ...
	ListSkeletonsInput struct {
		adminCom.Pagination
		Where []string `json:"where" form:"where"`
	}
	// ListSkeletonsOutput ...
	ListSkeletonsOutput struct {
		Skeletons []adminCom.SkeletonInterface `json:"skeletons"`
		Total     int                          `json:"total"`
	}
)

// ListSkeletons ...
func ListSkeletons(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &ListSkeletonsInput{}
		output = &ListSkeletonsOutput{
			Skeletons: []adminCom.SkeletonInterface{},
		}
		err error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"error":      &err,
		"statusCode": &statusCode,
	})

	if shouldBindQueryErr := c.ShouldBindQuery(input); shouldBindQueryErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindQuery(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindQueryErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindQueryErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	// call grpc ListFlavors
	listSkeletonsInput := &pb.ListInput{
		Limit:  int32(input.Limit),
		Offset: int32(input.Offset),
		Where:  input.Where,
	}
	listSkeletonsOutput, listSkeletonsErr := rds.ListSkeletons(listSkeletonsInput, c)
	if listSkeletonsErr != nil {
		if e, ok := tkErr.IsError(listSkeletonsErr); ok {
			switch e.Code() {
			case cCnt.GRPCWhereBindingErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.ControllerWhereQueryInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListSkeletons(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listSkeletonsInput),
		).Error(listSkeletonsErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	for _, data := range listSkeletonsOutput.Data {
		s := &adminCom.Skeleton{}
		s.ExtractByProto(data)
		output.Skeletons = append(output.Skeletons, s)
	}
	output.Total = int(listSkeletonsOutput.Count)

	utility.ResponseWithType(c, statusCode, output)
}
