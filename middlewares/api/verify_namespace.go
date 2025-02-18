package api

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/exp/slices"

	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type VerifyNamespaceInput struct {
	Namespace string
	_         struct{}
}

func VerifyNamespace(c *gin.Context) {

	var (
		funcName   = tkUtils.NameOfFunction().Name()
		requestID  = utility.MustGetContextRequestID(c)
		statusCode = http.StatusOK
		err        error
		input      = &VerifyNamespaceInput{
			Namespace: c.GetHeader(cnt.HdrNamespace),
		}
	)

	f := tracer.StartWithGinContext(c, funcName)

	defer f(tracer.Attributes{
		"input":      input,
		"err":        &err,
		"statusCode": &statusCode,
	})

	allowNS := mviper.GetStringSlice("RemoteDispatchService.scopes.allow_namespaces")
	if len(allowNS) > 0 {
		if !slices.Contains(allowNS, input.Namespace) {
			err = tkErr.New(cnt.MidNotAllowNamespaceErr)
			statusCode = http.StatusForbidden
			zap.L().With(
				zap.String(cnt.Middleware, "namespace valid"),
				zap.String(cnt.RequestID, requestID),
				zap.String("namespace", input.Namespace),
			).Error(err.Error())
			utility.ResponseWithType(c, statusCode, err)
			return
		}
	}
	c.Set(cnt.CtxNamespace, input.Namespace)
}
