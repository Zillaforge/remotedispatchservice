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
CountTask 查詢資料庫並且回傳滿足指定條件的 Tasks 筆數

errors:
- 15000000(internal server error)
*/
func (o *Operation) CountTask(ctx context.Context, input *common.CountTaskInput) (output *common.CountTaskOutput, err error) {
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

	output = &common.CountTaskOutput{}
	if countTaskErr := whereCascade(o.conn.WithContext(ctx).Model(&tables.Task{}), &input.Where).Count(&output.Count).Error; countTaskErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.WithContext(ctx).Model(...), &input.Where).Count(...).Error"),
			zap.String("name", GetTableName(&tables.Task{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(countTaskErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(countTaskErr)
		return
	}
	return
}
