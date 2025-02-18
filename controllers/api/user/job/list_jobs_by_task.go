package job

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	userCom "RemoteDispatchService/controllers/api/user/common"
	"RemoteDispatchService/utility"
	"fmt"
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
	// ListJobsByTaskInput ...
	ListJobsByTaskInput struct {
		userCom.Pagination
		Where []string `json:"where" form:"where"`
	}
	// ListJobsByTaskOutput ...
	ListJobsByTaskOutput struct {
		Jobs  []userCom.JobInterface `json:"jobs"`
		Total int                    `json:"total"`
	}
)

// ListJobsByTask ...
func ListJobsByTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &ListJobsByTaskInput{}
		output = &ListJobsByTaskOutput{
			Jobs: []userCom.JobInterface{},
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
		fmt.Sprintf("%s=%s", cnt.DBWhereProjectID, c.GetString(cnt.CtxProjectID)),
		fmt.Sprintf("%s=%s", cnt.DBWhereNamespace, c.GetString(cnt.CtxNamespace)),
		fmt.Sprintf("%s=%s", cnt.DBWhereTaskID, c.GetString(cnt.ParamTaskID)),
		fmt.Sprintf("%s=%s", cnt.DBWhereIsDeleted, "false"),
	)

	// call grpc ListJobs
	listJobsInput := &pb.ListInput{
		Limit:  int32(input.Limit),
		Offset: int32(input.Offset),
		Where:  input.Where,
	}
	listJobsOutput, err := rds.ListJobs(listJobsInput, c)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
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
		).Error(err.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	for _, data := range listJobsOutput.Data {
		r := &userCom.Job{}
		r.ExtractByProto(c, data)
		output.Jobs = append(output.Jobs, r)
	}
	output.Total = int(listJobsOutput.Count)

	utility.ResponseWithType(c, statusCode, output)
}
