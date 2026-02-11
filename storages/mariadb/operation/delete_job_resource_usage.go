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

// DeleteJobResourceUsage ...
func (o *Operation) DeleteJobResourceUsage(ctx context.Context, input *common.DeleteJobResourceUsageInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if deleteJobResourceUsageErr := o.conn.WithContext(ctx).Where("job_id = ?", input.JobID).Delete(&tables.JobResourceUsage{}).Error; deleteJobResourceUsageErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Delete(...).Error"),
			zap.String("name", GetTableName(&tables.JobResourceUsage{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(deleteJobResourceUsageErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(deleteJobResourceUsageErr)
		return
	}
	return
}
