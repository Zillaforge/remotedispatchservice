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

// ListSkeletons ...
func (o *Operation) ListSkeletons(ctx context.Context, input *common.ListSkeletonsInput) (output *common.ListSkeletonsOutput, err error) {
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

	output = &common.ListSkeletonsOutput{}
	limit, offset := -1, 0
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	if listSkeletonsErr := whereCascade(o.conn.WithContext(ctx).Limit(limit).Offset(offset), &input.Where).Find(&output.Skeletons).Error; listSkeletonsErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.WithContext(ctx).Limit(...).Offset(...), &input.Where).Find(...).Error"),
			zap.String("name", GetTableName(&tables.Skeleton{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(listSkeletonsErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(listSkeletonsErr)
		return
	}
	return
}
