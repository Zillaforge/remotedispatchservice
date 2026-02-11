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
DeleteTaskResourceMountRelation 在資料庫刪除指定 resource_id 與 task_id 的 Task REsource Mount Relation，
若 ID 不存在，則不回傳錯誤訊息

errors:
- 15000000(internal server error)
*/
func (o *Operation) DeleteTaskResourceMountRelation(ctx context.Context, input *common.DeleteTaskResourceMountRelationInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if deleteTaskResourceMountRelationErr := o.conn.WithContext(ctx).Where("resource_id = ? and task_id = ?", input.ResourceID, input.TaskID).Delete(&tables.TaskResourceMountRelation{}).Error; deleteTaskResourceMountRelationErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Where(...).Delete(...).Error"),
			zap.String("name", GetTableName(&tables.TaskResourceMountRelation{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(deleteTaskResourceMountRelationErr.Error())
		return tkErr.New(cnt.StorageInternalServerErr).WithInner(deleteTaskResourceMountRelationErr)
	}
	return nil
}
