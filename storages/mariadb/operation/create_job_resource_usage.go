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

// CreateJobResourceUsage ...
func (o *Operation) CreateJobResourceUsage(ctx context.Context, input *common.CreateJobResourceUsageInput) (output *common.CreateJobResourceUsageOutput, err error) {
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

	if createJobResourceUsageErr := o.conn.WithContext(ctx).Clauses(clause.Returning{}).Create(&input.JobResourceUsage).Error; createJobResourceUsageErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Clauses(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.JobResourceUsage{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(createJobResourceUsageErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(createJobResourceUsageErr)
		return
	}
	output = &common.CreateJobResourceUsageOutput{
		JobResourceUsage: input.JobResourceUsage,
	}
	return
}
