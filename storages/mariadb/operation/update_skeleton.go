package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

// UpdateSkeleton ...
func (o *Operation) UpdateSkeleton(ctx context.Context, input *common.UpdateSkeletonInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if updateSkeletonErr := o.conn.WithContext(ctx).Model(&tables.Skeleton{}).Where("id = ?", input.ID).Updates(queryConversion(*input.UpdateData)).Error; updateSkeletonErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Model(...).Where(...).Updates(queryConversion(...)).Error"),
			zap.String("name", GetTableName(&tables.Skeleton{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(updateSkeletonErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(updateSkeletonErr)
		return
	}
	return
}
