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

// UpdateJobResource ...
func (o *Operation) UpdateJobResource(ctx context.Context, input *common.UpdateJobResourceInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if updateJobResourceErr := o.conn.WithContext(ctx).
		Model(&tables.JobResource{}).Where("id = ?", input.ID).
		Updates(queryConversion(*input.UpdateData)).Error; updateJobResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Model(...).Where(...).Updates(queryConversion(...)).Error"),
			zap.String("name", GetTableName(&tables.JobResource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(updateJobResourceErr.Error())
		return tkErr.New(cnt.StorageInternalServerErr).WithInner(updateJobResourceErr)
	}
	return nil
}
