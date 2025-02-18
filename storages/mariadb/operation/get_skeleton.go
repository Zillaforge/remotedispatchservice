package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"
	"errors"

	"go.uber.org/zap"
	"gorm.io/gorm"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

// GetSkeleton ...
func (o *Operation) GetSkeleton(ctx context.Context, input *common.GetSkeletonInput) (output *common.GetSkeletonOutput, err error) {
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

	output = &common.GetSkeletonOutput{}
	if getSkeletonErr := o.conn.WithContext(ctx).Where("id = ?", input.ID).First(&output.Skeleton).Error; getSkeletonErr != nil {
		if errors.Is(getSkeletonErr, gorm.ErrRecordNotFound) {
			// Skeleton not found
			zap.L().With(
				zap.String(cnt.Storage, "record not found"),
				zap.String("name", GetTableName(&tables.Skeleton{})),
				zap.Any("value", input),
				zap.String(cnt.RequestID, requestID),
			).Warn(getSkeletonErr.Error())
			err = tkErr.New(cnt.StorageSkeletonNotFoundErr).WithInner(getSkeletonErr)
			return
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Where(...).First(...).Error"),
			zap.String("name", GetTableName(&tables.Skeleton{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(getSkeletonErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(getSkeletonErr)
		return
	}
	return
}
