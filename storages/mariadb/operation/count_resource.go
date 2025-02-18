package operation

import (
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	cnt "RemoteDispatchService/constants"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

// CountResource ...
func (o *Operation) CountResource(ctx context.Context, input *common.CountResourceInput) (output *common.CountResourceOutput, err error) {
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

	output = &common.CountResourceOutput{}
	if countResourceErr := whereCascade(o.conn.WithContext(ctx).Model(&tables.Resource{}), &input.Where).Count(&output.Count).Error; countResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.WithContext(ctx).Model(...), &input.Where).Count(...).Error"),
			zap.String("name", GetTableName(&tables.Resource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(countResourceErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(countResourceErr)
		return
	}
	return
}
