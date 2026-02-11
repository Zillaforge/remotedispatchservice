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
CreateTaskResourceMountRelation 在資料庫建立一筆 Task REsource Mount Relation

errors:
- 15000000(internal server error)
*/
func (o *Operation) CreateTaskResourceMountRelation(ctx context.Context, input *common.CreateTaskResourceMountRelationInput) (output *common.CreateTaskResourceMountRelationOutput, err error) {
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

	if createTaskResourceMountRelationErr := o.conn.WithContext(ctx).Clauses(clause.Returning{}).Create(&input.TaskResourceMountRelation).Error; createTaskResourceMountRelationErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Clauses(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.TaskResourceMountRelation{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(createTaskResourceMountRelationErr.Error())
		return nil, tkErr.New(cnt.StorageInternalServerErr).WithInner(createTaskResourceMountRelationErr)
	}
	return &common.CreateTaskResourceMountRelationOutput{
		TaskResourceMountRelation: input.TaskResourceMountRelation,
	}, nil
}
