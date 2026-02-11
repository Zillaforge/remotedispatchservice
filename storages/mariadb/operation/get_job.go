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
GetJob 在資料庫取得指定 ID 的 Job 資訊

errors:
- 15000000(internal server error)
- 15000007(job not found)
*/
func (o *Operation) GetJob(ctx context.Context, input *common.GetJobInput) (output *common.GetJobOutput, err error) {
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

	output = &common.GetJobOutput{}
	whereConditionMap := map[string]interface{}{"id": input.ID}
	if input.TaskID != "" {
		whereConditionMap["task_id"] = input.TaskID
	}
	if getJobErr := o.conn.WithContext(ctx).Where(whereConditionMap).First(&output.Job).Error; getJobErr != nil {
		if errors.Is(getJobErr, gorm.ErrRecordNotFound) {
			// Job not found
			return nil, tkErr.New(cnt.StorageJobNotFoundErr).WithInner(getJobErr)
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Where(...).First(...).Error"),
			zap.String("name", GetTableName(&tables.Job{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(getJobErr.Error())
		return nil, tkErr.New(cnt.StorageInternalServerErr).WithInner(getJobErr)
	}
	return output, nil
}
