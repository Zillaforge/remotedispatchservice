package operation

import (
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"
	"errors"

	cnt "RemoteDispatchService/constants"

	"go.uber.org/zap"
	"gorm.io/gorm"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
GetResource 從資料庫中查詢指定 ID 的 Resource 資訊並回傳

errors:
- 15000000(internal server error)
- 15000002(resource not found)
*/
func (o *Operation) GetResource(ctx context.Context, input *common.GetResourceInput) (output *common.GetResourceOutput, err error) {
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

	output = &common.GetResourceOutput{}
	if getResourceErr := o.conn.WithContext(ctx).Where("id = ?", input.ID).First(&output.Resource).Error; getResourceErr != nil {
		if errors.Is(getResourceErr, gorm.ErrRecordNotFound) {
			// Resource not found
			zap.L().With(
				zap.String(cnt.Storage, "record not found"),
				zap.String("name", GetTableName(&tables.Resource{})),
				zap.Any("value", input),
				zap.String(cnt.RequestID, requestID),
			).Warn(getResourceErr.Error())
			err = tkErr.New(cnt.StorageResourceNotFoundErr).WithInner(getResourceErr)
			return
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Where(...).First(...).Error"),
			zap.String("name", GetTableName(&tables.Resource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(getResourceErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(getResourceErr)
		return
	}
	return
}
