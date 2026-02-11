package job

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
	"RemoteDispatchService/utility"
	"fmt"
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
	// ListJobsByTaskInput ...
	ListJobsByTaskInput struct {
		adminCom.Pagination
		Where []string `json:"where" form:"where"`
		_     struct{}
	}
	// ListJobsByTaskOutput ...
	ListJobsByTaskOutput struct {
		Jobs  []adminCom.JobInterface `json:"jobs"`
		Total int                     `json:"total"`
		_     struct{}
	}
)

// ListJobsByTask ...
func ListJobsByTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &ListJobsByTaskInput{}
		output = &ListJobsByTaskOutput{
			Jobs: []adminCom.JobInterface{},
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

	input.Where = append(input.Where,
		fmt.Sprintf("%s=%s", cnt.DBWhereTaskID, c.GetString(cnt.ParamTaskID)),
	)

	// call grpc ListJobs
	listJobsInput := &pb.ListInput{
		Limit:  int32(input.Limit),
		Offset: int32(input.Offset),
		Where:  input.Where,
	}
	listJobsOutput, listJobsErr := rds.ListJobs(listJobsInput, c)
	if listJobsErr != nil {
		if e, ok := tkErr.IsError(listJobsErr); ok {
			switch e.Code() {
			case cCnt.GRPCWhereBindingErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.ControllerWhereQueryInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListJobs(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listJobsInput),
		).Error(listJobsErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	for _, data := range listJobsOutput.Data {
		r := &adminCom.Job{}
		r.ExtractByProto(c, data)
		output.Jobs = append(output.Jobs, r)
	}
	output.Total = int(listJobsOutput.Count)

	utility.ResponseWithType(c, statusCode, output)
}
