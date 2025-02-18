package api

import (
	auth "RemoteDispatchService/authentication"
	authCom "RemoteDispatchService/authentication/common"
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtil "pegasus-cloud.com/aes/toolkits/utilities"
)

type VerifyMembershipTokenInput struct {
	UserID     string
	ProjectID  string
	TenantRole string
	Frozen     bool
	_          struct{}
}

/*
VerifyMembershipToken ...

errors:
- 12000001(permission denied)
- 12000003(the membership has been frozen, please contact tenant of admin)
*/
func VerifyMembership(c *gin.Context) {
	f := tracer.StartWithGinContext(
		c,
		tkUtil.NameOfFunction().String(),
	)
	input := &VerifyMembershipTokenInput{}
	var statusCode int = http.StatusOK
	var message string
	var errCode int
	var requestID = utility.MustGetContextRequestID(c)
	defer f(tracer.Attributes{
		"input":      input,
		"statusCode": &statusCode,
		"message":    &message,
		"errCode":    &errCode,
	})

	input.UserID = c.GetString(cnt.CtxUserID)
	input.ProjectID = c.Param(cnt.ParamProjectID)
	input.ProjectID = func() string {
		// 透過 ProjectHybrid取得的ProjectID
		if v := c.GetString(cnt.CtxProjectID); v != "" {
			return v
		}
		// 透過Path取得的ProjectID
		return c.Param(cnt.ParamProjectID)
	}()
	if !checkUpstreamFromKong(c) {
		getMembershipInput := &authCom.GetMembershipInput{
			UserId:    input.UserID,
			ProjectId: input.ProjectID,
		}
		getMembershipOutput, getMembershipErr := auth.Use().GetMembership(c, getMembershipInput)
		if getMembershipErr != nil {
			if e, ok := tkErr.IsError(getMembershipErr); ok {
				switch e.Code() {
				case cnt.AuthMembershipNotFoundErrCode:
					statusCode = http.StatusForbidden
					errCode = cnt.MidPermissionDeniedErr.Code()
					message = cnt.MidPermissionDeniedErr.Message()
					utility.ResponseWithType(c, statusCode, &utility.ErrResponse{
						ErrorCode: errCode,
						Message:   message,
					})
					return
				}
			}
			zap.L().With(
				zap.String(cnt.Middleware, "authentication.Use().GetMembership(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getMembershipInput),
			).Error(getMembershipErr.Error())
			statusCode = http.StatusInternalServerError
			errCode = cnt.MidInternalServerErrorErrCode
			message = cnt.MidInternalServerErrorErrMsg
			utility.ResponseWithType(c, statusCode, &utility.ErrResponse{
				ErrorCode: errCode,
				Message:   message,
			})
			return
		}
		input.Frozen = getMembershipOutput.Frozen
		input.TenantRole = getMembershipOutput.TenantRole
	} else {
		// Frozen在 upstream就已經會阻擋，故不再做判斷
		input.TenantRole = kongTenantRoleConvert(c.GetHeader(cnt.HdrUserRoleFromKong))
	}
	c.Set(cnt.CtxProjectID, input.ProjectID)

	// 確認成員是否被凍結，若是則回傳錯誤訊息
	if input.Frozen {
		zap.L().With(
			zap.String(cnt.Middleware, "membership is frozen"),
			zap.String(cnt.RequestID, requestID),
		).Warn(cnt.MidMembershipHasBeenFrozenErr.Message())
		statusCode = http.StatusForbidden
		errCode = cnt.MidMembershipHasBeenFrozenErrCode
		message = cnt.MidMembershipHasBeenFrozenErrMsg
		utility.ResponseWithType(c, statusCode, &utility.ErrResponse{
			ErrorCode: errCode,
			Message:   message,
		})
		return
	}
	c.Set(cnt.CtxTenantRole, input.TenantRole)
	c.Next()
}

func checkUpstreamFromKong(c *gin.Context) bool {
	if c.GetHeader(cnt.HdrProjectIDFromKong) == "" ||
		c.GetHeader(cnt.HdrProjectActiveFromKong) == "" ||
		c.GetHeader(cnt.HdrUserRoleFromKong) == "" {
		return false
	}
	return true
}

func kongTenantRoleConvert(role string) string {
	switch strings.ToUpper(role) {
	case "TENANT-MEMBER", "TENANT_MEMBER":
		return cnt.TenantMember.String()
	case "TENANT-ADMIN", "TENANT_ADMIN", "SYSTEM-ADMIN", "SYSTEM_ADMIN":
		return cnt.TenantAdmin.String()
	case "TENANT-OWNER", "TENANT_OWNER":
		return cnt.TenantOwner.String()
	default:
		return ""
	}
}
