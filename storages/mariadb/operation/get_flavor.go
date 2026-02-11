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
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

// GetFlavor ...
func (o *Operation) GetFlavor(ctx context.Context, input *common.GetFlavorInput) (output *common.GetFlavorOutput, err error) {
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

	output = &common.GetFlavorOutput{}
	if getFlavorErr := o.conn.WithContext(ctx).Where("id = ?", input.ID).First(&output.Flavor).Error; getFlavorErr != nil {
		if errors.Is(getFlavorErr, gorm.ErrRecordNotFound) {
			// Flavor not found
			return nil, tkErr.New(cnt.StorageFlavorNotFoundErr).WithInner(getFlavorErr)
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Where(...).First(...).Error"),
			zap.String("name", GetTableName(&tables.Flavor{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(getFlavorErr.Error())
		return nil, tkErr.New(cnt.StorageInternalServerErr).WithInner(getFlavorErr)
	}
	return output, nil
}
