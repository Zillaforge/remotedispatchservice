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

// ListFlavors ...
func (o *Operation) ListFlavors(ctx context.Context, input *common.ListFlavorsInput) (output *common.ListFlavorsOutput, err error) {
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

	output = &common.ListFlavorsOutput{}
	limit, offset := -1, 0
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	if listFlavorsErr := whereCascade(o.conn.WithContext(ctx).Limit(limit).Offset(offset), &input.Where).Find(&output.Flavors).Error; listFlavorsErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.Limit(...).Offset(...).Find(...).Error"),
			zap.String("name", GetTableName(&tables.Flavor{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(listFlavorsErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(listFlavorsErr)
		return
	}
	return
}
