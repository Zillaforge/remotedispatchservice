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

// CountJobResourceUsage ...
func (o *Operation) CountJobResourceUsage(ctx context.Context, input *common.CountJobResourceUsageInput) (output *common.CountJobResourceUsageOutput, err error) {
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

	output = &common.CountJobResourceUsageOutput{}
	if countJobResourceUsageErr := whereCascade(o.conn.WithContext(ctx).Model(&tables.JobResourceUsage{}), &input.Where).Count(&output.Count).Error; countJobResourceUsageErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(...).Count(&output.Count).Error"),
			zap.String("name", GetTableName(&tables.JobResourceUsage{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(countJobResourceUsageErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(countJobResourceUsageErr)
		return
	}
	return
}
