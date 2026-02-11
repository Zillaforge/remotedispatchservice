package operation

import (
	"RemoteDispatchService/storages/common"
	mariadb_com "RemoteDispatchService/storages/mariadb/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	cnt "RemoteDispatchService/constants"

	"github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
DeleteResource 刪除資料庫中指定 Resource 紀錄

errors:
- 15000000(internal server error)
- 15000001(resource in use by task)
*/
func (o *Operation) DeleteResource(ctx context.Context, input *common.DeleteResourceInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if deleteResourceErr := o.conn.WithContext(ctx).Where(queryConversion(input.ResourceWhere)).Delete(&tables.Resource{}).Error; deleteResourceErr != nil {
		if sqlErr, ok := deleteResourceErr.(*mysql.MySQLError); ok {
			switch sqlErr.Number {
			// resource already by reference
			case mariadb_com.ER_ROW_IS_REFERENCED_2:
				zap.L().With(
					zap.String(cnt.Storage, "o.conn.WithContext(ctx).Where(queryConversion(...)).Delete(...).Error"),
					zap.String("name", GetTableName(&tables.Resource{})),
					zap.Any("value", input),
					zap.String(cnt.RequestID, requestID),
				).Warn(deleteResourceErr.Error())
				err = tkErr.New(cnt.StorageResourceInUseErr).WithInner(deleteResourceErr)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Where(queryConversion(...)).Delete(...).Error"),
			zap.String("name", GetTableName(&tables.Resource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(deleteResourceErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(deleteResourceErr)
		return
	}
	return
}
