package operation

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages/common"
	mariadbCom "RemoteDispatchService/storages/mariadb/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"github.com/go-sql-driver/mysql"
	"go.uber.org/zap"
	"gorm.io/gorm/clause"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
CreateJobResource 在資料庫的 JobResource 資料表中建立一筆新的 JobResource，
若 JobID 與 Type 組合已經存在，則回傳 job resource is already exist 錯誤訊息。

errors:
- 15000000(internal server error)
- 15000010(job resource is already exist)
*/
func (o *Operation) CreateJobResource(ctx context.Context, input *common.CreateJobResourceInput) (output *common.CreateJobResourceOutput, err error) {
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

	if createJobResourceErr := o.conn.WithContext(ctx).Clauses(clause.Returning{}).Create(&input.JobResource).Error; createJobResourceErr != nil {
		if sqlErr, ok := createJobResourceErr.(*mysql.MySQLError); ok {
			switch sqlErr.Number {
			case mariadbCom.ER_DUP_ENTRY:
				return nil, tkErr.New(cnt.StorageJobResourceIsAlreadyExistErr).WithInner(createJobResourceErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Storage, "o.conn.WithContext(...).Clauses(...).Create(...).Error"),
			zap.String("name", GetTableName(&tables.JobResource{})),
			zap.Any("value", input),
			zap.String(cnt.RequestID, requestID),
		).Error(createJobResourceErr.Error())
		err = tkErr.New(cnt.StorageInternalServerErr).WithInner(createJobResourceErr)
		return
	}
	output = &common.CreateJobResourceOutput{
		JobResource: input.JobResource,
	}
	return
}
