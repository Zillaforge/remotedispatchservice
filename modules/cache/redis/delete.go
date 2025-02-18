package redis

import (
	cnt "RemoteDispatchService/constants"
	proCom "RemoteDispatchService/modules/cache/common"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (r *RedisProvider) Delete(ctx context.Context, input *proCom.DeleteInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	intCMD := r.client.Del(ctx, input.Key)
	if intCMD.Err() != nil {
		zap.L().With(
			zap.String(cnt.Authentication, "r.client.Set(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("key", input.Key),
		).Error(intCMD.Err().Error())
		return tkErr.New(cnt.ModuleInternalServerErr).WithInner(intCMD.Err())
	}
	return nil
}
