package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
UpdateTask 在資料庫中針對某筆 Task 更新其資訊

errors:
- 15000000(internal server error)
*/
func (o *Operation) UpdateTask(ctx context.Context, input *common.UpdateTaskInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if updateTaskErr := o.conn.WithContext(ctx).Model(&tables.Task{}).Where("id = ?", input.ID).Updates(queryConversion(*input.UpdateData)).Error; updateTaskErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Model(...).Where(queryConversion(...)).Updates(queryConversion(...)).Error"),
			zap.String("name", GetTableName(&tables.Task{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(updateTaskErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(updateTaskErr)
		return
	}
	return
}
