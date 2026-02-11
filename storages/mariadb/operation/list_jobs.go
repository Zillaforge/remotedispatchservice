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

/*
ListJobs 查詢資料庫並且回傳滿足條件的 Job 資訊

errors:
- 15000000(internal server error)
*/
func (o *Operation) ListJobs(ctx context.Context, input *common.ListJobsInput) (output *common.ListJobsOutput, err error) {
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

	output = &common.ListJobsOutput{}
	limit, offset := -1, 0
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	con := whereCascade(o.conn.WithContext(ctx).Limit(limit).Offset(offset), &input.Where)

	if listJobsErr := con.Joins("Task").Order("created_at desc").Find(&output.Jobs).Error; listJobsErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.Limit(...).Offset(...), &input.Where).Find(...).Error"),
			zap.String("name", GetTableName(&tables.Job{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(listJobsErr.Error())
		return nil, tkErr.New(cnt.StorageInternalServerErr).WithInner(listJobsErr)
	}
	return output, nil
}
