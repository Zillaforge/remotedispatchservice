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

// CountJobResource ...
func (o *Operation) CountJobResource(ctx context.Context, input *common.CountJobResourceInput) (output *common.CountJobResourceOutput, err error) {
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

	output = &common.CountJobResourceOutput{}
	if countJobResourceErr := whereCascade(o.conn.WithContext(ctx).Model(&tables.JobResource{}), &input.Where).Count(&output.Count).Error; countJobResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.WithContext(ctx).Model(...), &input.Where).Count(...).Error"),
			zap.String("name", GetTableName(&tables.JobResource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(countJobResourceErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(countJobResourceErr)
		return
	}
	return
}
