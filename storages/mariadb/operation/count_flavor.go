package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

// CountFlavor ...
func (o *Operation) CountFlavor(ctx context.Context, input *common.CountFlavorInput) (output *common.CountFlavorOutput, err error) {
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

	output = &common.CountFlavorOutput{}
	if countFlavorErr := whereCascade(o.conn.WithContext(ctx).Model(&tables.Flavor{}), &input.Where).Count(&output.Count).Error; countFlavorErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Model(...).Count(...).Error"),
			zap.String("name", GetTableName(&tables.Flavor{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(countFlavorErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(countFlavorErr)
		return
	}
	return
}
