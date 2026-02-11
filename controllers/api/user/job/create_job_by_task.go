package job

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	userCom "RemoteDispatchService/controllers/api/user/common"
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
	CreateJobByTaskInput struct {
		Scheme    *string `json:"scheme"`
		OutputURI *string `json:"outputUri"`
		TaskID    string  `json:"-"`
		_         struct{}
	}

	CreateJobByTaskOutput userCom.JobInterface
)

// CreateJobByTask ...
func CreateJobByTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &CreateJobByTaskInput{
			TaskID: c.GetString(cnt.ParamTaskID),
		}
		output = (CreateJobByTaskOutput)(&userCom.Job{})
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

	createJobInput := &pb.CreateJobInput{
		Scheme:    input.Scheme,
		OutputURI: input.OutputURI,
		TaskID:    input.TaskID,
	}
	createJobOutput, createJobErr := rds.CreateJob(createJobInput, c)
	if createJobErr != nil {
		if e, ok := tkErr.IsError(createJobErr); ok {
			switch e.Code() {
			case cCnt.GRPCTaskNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.UserAPITaskNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCJobSchemeInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIJobSchemeInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCJobInvalidGenericResourceSpecificationErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIJobInvalidGenericResourceSpecificationErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskMissingImageTypeResourceErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPITaskMissingImageTypeResourceErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.CreateJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createJobInput),
		).Error(createJobErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	// set the job info for log
	c.Set(cnt.CtxJobLogInfo, createJobOutput)

	output.ExtractByProto(c, createJobOutput)
	utility.ResponseWithType(c, statusCode, output)
}
