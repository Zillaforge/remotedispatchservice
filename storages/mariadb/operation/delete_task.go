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
DeleteTask 在資料庫中刪除指定 ID 的 Task

errors:
- 15000000(internal server error)
*/
func (o *Operation) DeleteTask(ctx context.Context, input *common.DeleteTaskInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if deleteTaskErr := o.conn.WithContext(ctx).Where("id = ?", input.ID).Delete(&tables.Task{}).Error; deleteTaskErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Delete(...).Error"),
			zap.String("name", GetTableName(&tables.Task{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(deleteTaskErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(deleteTaskErr)
		return
	}
	return
}
