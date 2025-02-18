package system

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	util "RemoteDispatchService/utility"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type GetScopesInput struct {
	Key       *string `form:"key"`
	OnlyValue *bool   `form:"onlyValue"`
}
type ScopesMap map[string]interface{}

func GetScopes(c *gin.Context) {
	var (
		err    error
		input  = &GetScopesInput{}
		Scopes = ScopesMap{
			"allow_namespaces": mviper.Get("RemoteDispatchService.scopes.allow_namespaces"),
			"allow_providers": func(namespace string) (providers interface{}) {
				if c.Request.Header.Get(cnt.HdrNamespace) == "" {
					return mviper.Get("RemoteDispatchService.scopes.allow_providers")
				}
				return mviper.GetStringSlice(fmt.Sprintf("dispatch.provider_rules.%s", namespace))
			}(c.Request.Header.Get(cnt.HdrNamespace)),
			"allow_partitions": mviper.Get("RemoteDispatchService.scopes.allow_partitions"),
		}
		output     interface{} = nil
		funcName               = tkUtils.NameOfFunction().Name()
		requestID              = util.MustGetContextRequestID(c)
		statusCode int         = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"output":     output,
		"error":      &err,
		"statusCode": &statusCode,
	})

	if err = api.ShouldBindWithBinders(c, input, binding.Query); err != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindWithBinders()"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(err.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(err)
		util.ResponseWithType(c, statusCode, err)
		return
	}

	if input.Key != nil {
		v, ok := Scopes[*input.Key]
		if !ok {
			err = tkErr.New(cnt.ControllerScopeNotFoundErr, *input.Key)
			zap.L().With(
				zap.String(cnt.Controller, "Scopes[*input.Key]"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", input),
			).Error(err.Error())
			statusCode = http.StatusNotFound
			util.ResponseWithType(c, statusCode, err)
			return
		}
		if input.OnlyValue != nil {
			output = v
			util.ResponseWithType(c, statusCode, v)
			return
		}
		output = ScopesMap{
			*input.Key: v,
		}
		util.ResponseWithType(c, statusCode, output)
		return
	}
	output = Scopes
	util.ResponseWithType(c, statusCode, output)
}
