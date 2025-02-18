package operation

import (
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	cnt "RemoteDispatchService/constants"

	"go.uber.org/zap"
	"gorm.io/gorm/clause"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

// ListResources ...
func (o *Operation) ListResources(ctx context.Context, input *common.ListResourcesInput) (output *common.ListResourcesOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"error":  &err,
	})

	output = &common.ListResourcesOutput{}
	limit, offset := -1, 0
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	if listResourcesErr := whereCascade(o.conn.Model(&tables.Resource{}), &input.Where).
		Limit(limit).
		Offset(offset).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "created_at"}, Desc: true}).
		Find(&output.Resources).Error; listResourcesErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(...)"),
			zap.String("name", GetTableName(&tables.Resource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(listResourcesErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(listResourcesErr)
		return
	}
	return
}
