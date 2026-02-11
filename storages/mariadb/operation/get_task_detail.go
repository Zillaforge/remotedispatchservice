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
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
GetTaskDetail 在資料庫中將 Skeleton, Flavor, TaskResourceMountRelations 與 Task 資料表進行 JOIN，
並將指定 ID 的 Task 與其相關資訊一併回傳

errors:
- 15000000(internal server error)
- 15000008(task not found)
*/
func (o *Operation) GetTaskDetail(ctx context.Context, input *common.GetTaskInput) (output *common.GetTaskOutput, err error) {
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
	if getTaskDetailErr := o.conn.WithContext(ctx).Joins("Skeleton").Joins("Flavor").Preload("TaskResourceMountRelations").Preload("TaskResourceMountRelations.Resource").First(&output.Task, "task.id = ?", input.ID).Error; getTaskDetailErr != nil {
		if errors.Is(getTaskDetailErr, gorm.ErrRecordNotFound) {
			// Task not found
			zap.L().With(
				zap.String(cnt.Storage, "record not found"),
				zap.String("name", GetTableName(&tables.Task{})),
				zap.Any("value", input),
				zap.String(cnt.RequestID, requestID),
			).Warn(getTaskDetailErr.Error())
			err = tkErr.New(cnt.StorageTaskNotFoundErr).WithInner(getTaskDetailErr)
			return
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Joins(...).Joins(...).Preload(...).Preload(...).First(...).Error"),
			zap.String("name", GetTableName(&tables.Task{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(getTaskDetailErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(getTaskDetailErr)
		return
	}
	return
}
