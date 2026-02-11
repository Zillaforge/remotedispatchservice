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
DeleteJob 在資料庫中刪除指定 ID 的 Job

errors:
- 15000000(internal server error)
*/
func (o *Operation) DeleteJob(ctx context.Context, input *common.DeleteJobInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": input,
		"error": &err,
	})
	whereConditionMap := map[string]interface{}{"id": input.ID}
	if input.TaskID != "" {
		whereConditionMap["task_id"] = input.TaskID
	}
	if deleteJobErr := o.conn.WithContext(ctx).Where(whereConditionMap).Delete(&tables.Job{}).Error; deleteJobErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Delete(...).Error"),
			zap.String("name", GetTableName(&tables.Job{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(deleteJobErr.Error())
		return tkErr.New(cnt.StorageInternalServerErr).WithInner(deleteJobErr)
	}
	return nil
}
