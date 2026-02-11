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
UpdateJob 在資料庫中針對某筆 Job 更新其資訊

errors:
- 15000000(internal server error)
*/
func (o *Operation) UpdateJob(ctx context.Context, input *common.UpdateJobInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})

	whereConditionMap := map[string]interface{}{"id": input.ID}
	if input.TaskID != "" {
		whereConditionMap["task_id"] = input.TaskID
	}
	if updateJobErr := o.conn.WithContext(ctx).
		Model(&tables.Job{}).Where(whereConditionMap).
		Updates(queryConversion(*input.UpdateData)).Error; updateJobErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Model(...).Where(queryConversion(...)).Updates(queryConversion(...)).Error"),
			zap.String("name", GetTableName(&tables.Job{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(updateJobErr.Error())
		return tkErr.New(cnt.StorageInternalServerErr).WithInner(updateJobErr)
	}
	return nil
}
