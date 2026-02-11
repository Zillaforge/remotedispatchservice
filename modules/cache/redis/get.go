package redis

import (
	cnt "RemoteDispatchService/constants"
	proCom "RemoteDispatchService/modules/cache/common"
	"RemoteDispatchService/utility"
	"context"

	"github.com/go-redis/redis/v8"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
Get 透過指定的 Key 取得對應的 Value。若不存在則回傳錯誤訊息。

errors:
- 16000000(internal server error)
- 16050000(key not found)
*/
func (r *RedisProvider) Get(ctx context.Context, input *proCom.GetInput) (output *proCom.GetOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"error":  &err,
	})
	getCMD := r.client.Get(ctx, input.Key)
	if getCMD.Err() != nil {
		if getCMD.Err() == redis.Nil {
			return nil, tkErr.New(cnt.RedisModuleKeyNotFoundErr)
		}
		zap.L().With(
			zap.String(cnt.Authentication, "r.client.Get(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("key", input.Key),
		).Error(getCMD.Err().Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(getCMD.Err())
	}
	bytesOutput, bytesErr := getCMD.Bytes()
	if bytesErr != nil {
		zap.L().With(
			zap.String(cnt.Authentication, "GetCMD.Bytes()"),
			zap.String(cnt.RequestID, requestID),
		).Error(bytesErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(bytesErr)
	}
	return &proCom.GetOutput{
		Value: bytesOutput,
	}, nil
}
