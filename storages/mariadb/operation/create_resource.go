package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	"gorm.io/gorm/clause"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
CreateResource 在資料庫的 Resource 資料表中建立一筆 Resource

errors:
- 15000000(internal server error)
*/
func (o *Operation) CreateResource(ctx context.Context, input *common.CreateResourceInput) (output *common.CreateResourceOutput, err error) {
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

	if createResourceErr := o.conn.WithContext(ctx).Clauses(clause.Returning{}).Create(&input.Resource).Error; createResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Clauses(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.Task{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(createResourceErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(createResourceErr)
		return
	}
	output = &common.CreateResourceOutput{
		Resource: input.Resource,
	}
	return
}
