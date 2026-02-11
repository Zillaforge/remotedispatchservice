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
CountJob 查詢資料庫並且回傳滿足指定條件的 Jobs 筆數

errors:
- 15000000(internal server error)
*/
func (o *Operation) CountJob(ctx context.Context, input *common.CountJobInput) (output *common.CountJobOutput, err error) {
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

	con := whereCascade(o.conn.WithContext(ctx).Model(&tables.Job{}), &input.Where)

	output = &common.CountJobOutput{}
	if countJobErr := con.Joins("Task").Count(&output.Count).Error; countJobErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "whereCascade(o.conn.WithContext(ctx).Model(...), &input.Where).Count(...).Error"),
			zap.String("name", GetTableName(&tables.Job{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(countJobErr.Error())
		return nil, tkErr.New(cnt.StorageInternalServerErr).WithInner(countJobErr)
	}
	return output, nil
}
