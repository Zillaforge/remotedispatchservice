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

// ListJobResources ...
func (o *Operation) ListJobResources(ctx context.Context, input *common.ListJobResourcesInput) (output *common.ListJobResourcesOutput, err error) {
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

	output = &common.ListJobResourcesOutput{}
	limit, offset := -1, 0
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	if listJobResourcesErr := whereCascade(o.conn.WithContext(ctx).Limit(limit).Offset(offset), &input.Where).Find(&output.JobResources).Error; listJobResourcesErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.Limit(...).Offset(...), &input.Where).Find(...).Error"),
			zap.String("name", GetTableName(&tables.JobResource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(listJobResourcesErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(listJobResourcesErr)
		return
	}
	return
}
