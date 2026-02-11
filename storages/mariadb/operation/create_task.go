package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm/clause"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
CreateTask 在資料庫中建立一筆 Task

errors:
- 15000000(internal server error)
*/
func (o *Operation) CreateTask(ctx context.Context, input *common.CreateTaskInput) (output *common.CreateTaskOutput, err error) {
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

	if createTaskErr := o.conn.WithContext(ctx).Clauses(clause.Returning{}).Create(&input.Task).Error; createTaskErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Clauses(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.Task{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(createTaskErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(createTaskErr)
		return
	}
	output = &common.CreateTaskOutput{
		Task: input.Task,
	}
	return
}
