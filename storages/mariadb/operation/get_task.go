package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"
	"errors"

	"go.uber.org/zap"
	"gorm.io/gorm"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
GetTask 在資料庫取得指定 ID 的 Task 資訊

errors:
- 15000000(internal server error)
- 15000008(task not found)
*/
func (o *Operation) GetTask(ctx context.Context, input *common.GetTaskInput) (output *common.GetTaskOutput, err error) {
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

	output = &common.GetTaskOutput{}
	if getTaskErr := o.conn.WithContext(ctx).Where("id = ?", input.ID).First(&output.Task).Error; getTaskErr != nil {
		if errors.Is(getTaskErr, gorm.ErrRecordNotFound) {
			// Task not found
			zap.L().With(
				zap.String(cnt.Storage, "record not found"),
				zap.String("name", GetTableName(&tables.Task{})),
				zap.Any("value", input),
				zap.String(cnt.RequestID, requestID),
			).Warn(getTaskErr.Error())
			err = tkErr.New(cnt.StorageTaskNotFoundErr).WithInner(getTaskErr)
			return
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Where(...).First(...).Error"),
			zap.String("name", GetTableName(&tables.Task{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(getTaskErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(getTaskErr)
		return
	}
	return
}
