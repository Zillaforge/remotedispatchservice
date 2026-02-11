package api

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
	VerifyTaskInput struct {
		ID     string
		UserID string
		_      struct{}
	}
)

func VerifyTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &VerifyTaskInput{
			ID:     c.Param(cnt.ParamTaskID),
			UserID: c.GetString(cnt.CtxUserID),
		}
		err error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"error":      &err,
		"statusCode": &statusCode,
	})

	getTaskInput := &pb.GetTaskInput{
		ID: input.ID,
	}
	getTaskOutput, getTaskErr := rds.GetTask(getTaskInput, c)
	if getTaskErr != nil {
		if e, ok := tkErr.IsError(getTaskErr); ok {
			switch e.Code() {
			case cCnt.GRPCTaskNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.MidTaskNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
			zap.L().With(
				zap.String(cnt.Middleware, "rds.GetTask(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getTaskInput),
			).Error(getTaskErr.Error())
			statusCode = http.StatusInternalServerError
			err = tkErr.New(cnt.MidInternalServerErrorErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}

	// 若 Task 的 UserID 與當前的使用者 ID 不相同時，且 Tenant Role 為 Member 時
	// 則回傳 Task Not Found 錯誤
	if getTaskOutput.UserID != input.UserID {
		if c.GetString(cnt.CtxTenantRole) == cnt.TenantMember.String() {
			statusCode = http.StatusNotFound
			err = tkErr.New(cnt.UserAPITaskNotFoundErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}

	c.Set(cnt.ParamTaskID, input.ID)
	c.Next()
}
