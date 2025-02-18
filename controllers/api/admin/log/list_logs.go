package log

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	adminCom "RemoteDispatchService/controllers/api/user/common"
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
	ListLogsInput struct {
		adminCom.Pagination
		Where []string `json:"where" form:"where"`
		_     struct{}
	}
	ListLogsOutput struct {
		Logs  []string `json:"logs"`
		Total int      `json:"total"`
		_     struct{}
	}
)

// ListLogs ...
func ListLogs(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &ListLogsInput{}
		output = &ListLogsOutput{}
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

	if shouldBindQueryErr := c.ShouldBindQuery(input); shouldBindQueryErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWith(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindQueryErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindQueryErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	// 將 URL 中的 JobID 當作 Where 條件進行篩選
	input.Where = append(input.Where, fmt.Sprintf("%s=%s", cnt.DBWhereJobID, c.GetString(cnt.ParamJobID)))

	// 呼叫 ListLogs gRPC function 取得指定 JobID 的所有 Log 檔案名稱
	listLogsInput := &pb.ListInput{
		Limit:  int32(input.Limit),
		Offset: int32(input.Offset),
		Where:  input.Where,
	}
	listLogsOutput, listLogsErr := rds.ListLogs(listLogsInput, c)
	if listLogsErr != nil {
		if e, ok := tkErr.IsError(listLogsErr); ok {
			switch e.Code() {
			case cCnt.GRPCWhereBindingErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.ControllerWhereQueryInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCJobNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIJobNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCLogJobIDIsRequiredErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIJobIDIsRequiredErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListLogs(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listLogsInput),
		).Error(listLogsErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.Logs = append(output.Logs, listLogsOutput.Data...)
	output.Total = int(listLogsOutput.Count)
	utility.ResponseWithType(c, statusCode, output)
}
