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
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

// DeleteFlavor ...
func (o *Operation) DeleteFlavor(ctx context.Context, input *common.DeleteFlavorInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if deleteFlavorErr := o.conn.WithContext(ctx).Where("id = ?", input.ID).Delete(&tables.Flavor{}).Error; deleteFlavorErr != nil {
		if sqlErr, ok := deleteFlavorErr.(*mysql.MySQLError); ok {
			switch sqlErr.Number {
			// flavor already by reference
			case mariadb_com.ER_ROW_IS_REFERENCED_2:
				zap.L().With(
					zap.String(cnt.Storage, "o.conn.WithContext(ctx).Delete(...).Error"),
					zap.String("name", GetTableName(&tables.Flavor{})),
					zap.Any("value", input),
					zap.String(cnt.RequestID, requestID),
				).Warn(deleteFlavorErr.Error())
				err = tkErr.New(cnt.StorageFlavorInUseErr).WithInner(deleteFlavorErr)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Delete(...).Error"),
			zap.String("name", GetTableName(&tables.Flavor{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(deleteFlavorErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(deleteFlavorErr)
		return
	}
	return
}
