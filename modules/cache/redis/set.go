package redis

import (
	cnt "RemoteDispatchService/constants"
	proCom "RemoteDispatchService/modules/cache/common"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (r *RedisProvider) Set(ctx context.Context, input *proCom.SetInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	setCMD := r.client.Set(ctx, input.Key, input.Value, input.TTL)
	if setCMD.Err() != nil {
		zap.L().With(
			zap.String(cnt.Authentication, "r.client.Set(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("key", input.Key),
		).Error(setCMD.Err().Error())
		return tkErr.New(cnt.ModuleInternalServerErr).WithInner(setCMD.Err())
	}
	return nil
}
