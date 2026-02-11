package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	mariadb_com "RemoteDispatchService/storages/mariadb/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

// DeleteSkeleton ...
func (o *Operation) DeleteSkeleton(ctx context.Context, input *common.DeleteSkeletonInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if deleteSkeletonErr := o.conn.WithContext(ctx).Where("id = ?", input.ID).Delete(&tables.Skeleton{}).Error; deleteSkeletonErr != nil {
		if sqlErr, ok := deleteSkeletonErr.(*mysql.MySQLError); ok {
			switch sqlErr.Number {
			// resource already by reference
			case mariadb_com.ER_ROW_IS_REFERENCED_2:
				zap.L().With(
					zap.String(cnt.Storage, "o.conn.WithContext(ctx).Where(...).Delete(...).Error"),
					zap.String("name", GetTableName(&tables.Skeleton{})),
					zap.Any("value", input),
					zap.String(cnt.RequestID, requestID),
				).Warn(deleteSkeletonErr.Error())
				err = tkErr.New(cnt.StorageSkeletonInUseErr).WithInner(deleteSkeletonErr)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Where(...).Delete(...).Error"),
			zap.String("name", GetTableName(&tables.Skeleton{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(deleteSkeletonErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(deleteSkeletonErr)
		return
	}
	return
}
