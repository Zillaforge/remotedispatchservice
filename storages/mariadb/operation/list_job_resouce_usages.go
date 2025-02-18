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

// ListJobResourceUsages ...
func (o *Operation) ListJobResourceUsages(ctx context.Context, input *common.ListJobResourceUsagesInput) (output *common.ListJobResourceUsagesOutput, err error) {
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

	output = &common.ListJobResourceUsagesOutput{}
	limit, offset := -1, 0
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	if listJobResourceUsagesErr := whereCascade(o.conn.WithContext(ctx).Limit(limit).Offset(offset), &input.Where).Find(&output.JobResourceUsages).Error; listJobResourceUsagesErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.Limit(...).Offset(...), &input.Where).Find(...).Error"),
			zap.String("name", GetTableName(&tables.JobResourceUsage{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(listJobResourceUsagesErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(listJobResourceUsagesErr)
		return
	}
	return
}
