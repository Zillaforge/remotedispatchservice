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

// CountSkeleton ...
func (o *Operation) CountSkeleton(ctx context.Context, input *common.CountSkeletonInput) (output *common.CountSkeletonOutput, err error) {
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

	output = &common.CountSkeletonOutput{}
	if countSkeletonErr := whereCascade(o.conn.WithContext(ctx).Model(&tables.Skeleton{}), &input.Where).Count(&output.Count).Error; countSkeletonErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.WithContext(ctx).Model(...), &input.Where).Count(...).Error"),
			zap.String("name", GetTableName(&tables.Skeleton{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(countSkeletonErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(countSkeletonErr)
		return
	}
	return
}
