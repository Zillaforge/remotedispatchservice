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
ListTasks 查詢資料庫並且回傳滿足條件的 Task 資訊

errors:
- 15000000(internal server error)
*/
func (o *Operation) ListTasks(ctx context.Context, input *common.ListTasksInput) (output *common.ListTasksOutput, err error) {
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

	output = &common.ListTasksOutput{}
	limit, offset := -1, 0
	if input.Pagination != nil {
		limit = input.Pagination.Limit
		offset = input.Pagination.Offset
	}
	if listTasksErr := whereCascade(o.conn.WithContext(ctx).Limit(limit).Offset(offset), &input.Where).Find(&output.Tasks).Error; listTasksErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.Limit(...).Offset(...), &input.Where).Find(...).Error"),
			zap.String("name", GetTableName(&tables.Task{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(listTasksErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(listTasksErr)
		return
	}
	return
}
