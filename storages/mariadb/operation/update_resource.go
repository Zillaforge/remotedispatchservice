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

// UpdateResource ...
func (o *Operation) UpdateResource(ctx context.Context, input *common.UpdateResourceInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	updateMap := queryConversion(*input.UpdateData)

	if input.UpdateData.ExpiredAt != nil {
		// if the update expired_at is zero clean the expired_at
		if input.UpdateData.ExpiredAt.IsZero() {
			updateMap["expired_at"] = nil
		}
	}
	if updateResourceErr := o.conn.WithContext(ctx).Model(&tables.Resource{}).Where("id = ?", input.ID).Updates(updateMap).Error; updateResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Model(...).Where(queryConversion(...)).Updates(...).Error"),
			zap.String("name", GetTableName(&tables.Resource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(updateResourceErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(updateResourceErr)
		return
	}
	return
}
