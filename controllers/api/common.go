package api

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

var (
	validate = validator.New()
)

func init() {
	validate.SetTagName("binding")
}

func ShouldBindWithBinders(c *gin.Context, obj any, bindings ...binding.Binding) error {
	for _, binder := range bindings {
		if err := c.ShouldBindWith(obj, binder); err != nil {
			zap.L().With(
				zap.String(cnt.Controller, "c.ShouldBindWith()"),
				zap.String(cnt.RequestID, utility.MustGetContextRequestID(c)),
				zap.String("binding", binder.Name()),
				zap.Any("input", obj),
			).Error(err.Error())
			return err
		}
	}

	return validate.Struct(obj)
}
