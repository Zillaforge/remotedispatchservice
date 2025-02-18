package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

// DeleteJobResource ...
func (o *Operation) DeleteJobResource(ctx context.Context, input *common.DeleteJobResourceInput) (err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"error": &err,
	})
	if deleteJobResourceErr := o.conn.WithContext(ctx).Where(queryConversion(input.DeleteWhere)).Delete(&tables.JobResource{}).Error; deleteJobResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(ctx).Delete(...).Error"),
			zap.String("name", GetTableName(&tables.JobResource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(deleteJobResourceErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(deleteJobResourceErr)
		return
	}
	return
}
