package task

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
	// ListTasksInput ...
	ListTasksInput struct {
		userCom.Pagination
		ProjectID string   `json:"-"`
		UserID    string   `json:"-"`
		Namespace string   `json:"-"`
		Where     []string `json:"where" form:"where"`
		_         struct{}
	}
	// ListTasksOutput ...
	ListTasksOutput struct {
		Tasks []userCom.TaskInterface `json:"tasks"`
		Total int                     `json:"total"`
		_     struct{}
	}
)

// ListTasks ...
func ListTasks(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &ListTasksInput{
			ProjectID: c.GetString(cnt.CtxProjectID),
			UserID:    c.GetString(cnt.CtxUserID),
			Namespace: c.GetString(cnt.CtxNamespace),
		}
		output = &ListTasksOutput{
			Tasks: []userCom.TaskInterface{},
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
		fmt.Sprintf("%s=%s", cnt.DBWhereProjectID, input.ProjectID),
		fmt.Sprintf("%s=%s", cnt.DBWhereNamespace, input.Namespace),
		fmt.Sprintf("%s=%s", cnt.DBWhereIsDeleted, "false"),
	)
	if c.GetString(cnt.CtxTenantRole) == cnt.TenantMember.String() {
		input.Where = append(input.Where, fmt.Sprintf("%s=%s", cnt.DBWhereUserID, input.UserID))
	}

	// call grpc ListTasks
	listTasksInput := &pb.ListInput{
		Limit:  int32(input.Limit),
		Offset: int32(input.Offset),
		Where:  input.Where,
	}
	listTasksOutput, listTasksErr := rds.ListTasks(listTasksInput, c)
	if listTasksErr != nil {
		if e, ok := tkErr.IsError(listTasksErr); ok {
			switch e.Code() {
			case cCnt.GRPCWhereBindingErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.ControllerWhereQueryInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListTasks(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listTasksInput),
		).Error(listTasksErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	for _, data := range listTasksOutput.Data {
		r := &userCom.Task{}
		r.ExtractByProto(c, data)
		output.Tasks = append(output.Tasks, r)
	}

	output.Total = int(listTasksOutput.Count)
	utility.ResponseWithType(c, statusCode, output)
}
