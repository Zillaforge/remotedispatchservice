package api

import (
	cnt "RemoteDispatchService/constants"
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
	VerifyResourceInput struct {
		ID        string
		Namespace string
		UserID    string
		_         struct{}
	}
)

func VerifyResource(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &VerifyResourceInput{
			ID:        c.Param(cnt.ParamResourceID),
			Namespace: c.GetString(cnt.CtxNamespace),
			UserID:    c.GetString(cnt.CtxUserID),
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

	// 透過 GetResource gRPC function 檢查 Resource ID 是否存在
	getResourceInput := &pb.GetResourceInput{
		ID: input.ID,
	}
	getResourceOutput, getResourceErr := rds.GetResource(getResourceInput, c)
	if getResourceErr != nil {
		if e, ok := tkErr.IsError(getResourceErr); ok {
			switch e.Code() {
			case cCnt.GRPCResourceNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.MidResourceNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
			zap.L().With(
				zap.String(cnt.Middleware, "rds.GetResource(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getResourceInput),
			).Error(getResourceErr.Error())
			statusCode = http.StatusInternalServerError
			err = tkErr.New(cnt.MidInternalServerErrorErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}

	if !c.GetBool(cnt.CtxIsSystemAdmin) {
		// 若不是 System Admin 時，需帶入的 Namespace 與先前建立 Resource 的 Namespace 進行比較，若不同則回傳 Resource Not Found 錯誤
		if input.Namespace != getResourceOutput.Namespace {
			statusCode = http.StatusNotFound
			err = tkErr.New(cnt.MidResourceNotFoundErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}

	/// 若 Resource 的 UserID 與當前的使用者 ID 不相同時，且 Tenant Role 為 Member 時
	// 則回傳 Resource Not Found 錯誤
	if getResourceOutput.UserID != input.UserID {
		if c.GetString(cnt.CtxTenantRole) == cnt.TenantMember.String() {
			statusCode = http.StatusNotFound
			err = tkErr.New(cnt.UserAPIResourceNotFoundErr)
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}

	c.Set(cnt.ParamResourceID, input.ID)
	c.Next()
}
