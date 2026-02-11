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
CreateJob 在資料庫的 Job 資料表中建立一筆新的 Job

errors:
- 15000000(internal server error)
*/
func (o *Operation) CreateJob(ctx context.Context, input *common.CreateJobInput) (output *common.CreateJobOutput, err error) {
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

	if createJobErr := o.conn.WithContext(ctx).Clauses(clause.Returning{}).Create(&input.Job).Error; createJobErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Clauses(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.Job{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(createJobErr.Error())
		return nil, tkErr.New(cnt.StorageInternalServerErr).WithInner(createJobErr)
	}
	return &common.CreateJobOutput{
		Job: input.Job,
	}, nil
}
