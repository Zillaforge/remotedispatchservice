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

// UpdateFlavor ...
func (o *Operation) UpdateFlavor(ctx context.Context, input *common.UpdateFlavorInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if updateFlavorErr := o.conn.WithContext(ctx).Model(&tables.Flavor{}).Where("id = ?", input.ID).Updates(queryConversion(*input.UpdateData)).Error; updateFlavorErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Model(...).Where(queryConversion(...)).Updates(queryConversion(...)).Error"),
			zap.String("name", GetTableName(&tables.Flavor{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(updateFlavorErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(updateFlavorErr)
		return
	}
	return
}
