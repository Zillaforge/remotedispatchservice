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

// CreateFlavor ...
func (o *Operation) CreateFlavor(ctx context.Context, input *common.CreateFlavorInput) (output *common.CreateFlavorOutput, err error) {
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

	if createFlavorErr := o.conn.WithContext(ctx).Clauses(clause.Returning{}).Create(&input.Flavor).Error; createFlavorErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Clauses(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.Flavor{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(createFlavorErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(createFlavorErr)
		return
	}
	output = &common.CreateFlavorOutput{
		Flavor: input.Flavor,
	}
	return
}
