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

// GetJobResource ...
func (o *Operation) GetJobResource(ctx context.Context, input *common.GetJobResourceInput) (output *common.GetJobResourceOutput, err error) {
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

	output = &common.GetJobResourceOutput{}
	if getJobResErr := o.conn.WithContext(ctx).Where("id = ?", input.ID).First(&output.JobResource).Error; getJobResErr != nil {
		if errors.Is(getJobResErr, gorm.ErrRecordNotFound) {
			// JobResource not found
			return nil, tkErr.New(cnt.StorageJobResourceNotFoundErr).WithInner(getJobResErr)
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Where(...).First(...).Error"),
			zap.String("name", GetTableName(&tables.JobResource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(getJobResErr.Error())
		return nil, tkErr.New(cnt.StorageInternalServerErr).WithInner(getJobResErr)
	}
	return output, nil
}
