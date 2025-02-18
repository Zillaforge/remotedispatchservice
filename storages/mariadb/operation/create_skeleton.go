package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm/clause"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

// CreateSkeleton ...
func (o *Operation) CreateSkeleton(ctx context.Context, input *common.CreateSkeletonInput) (output *common.CreateSkeletonOutput, err error) {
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

	if createSkeletonErr := o.conn.WithContext(ctx).Clauses(clause.Returning{}).Create(&input.Skeleton).Error; createSkeletonErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Clauses(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.Skeleton{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(createSkeletonErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(createSkeletonErr)
		return
	}
	output = &common.CreateSkeletonOutput{
		Skeleton: input.Skeleton,
	}
	return
}
