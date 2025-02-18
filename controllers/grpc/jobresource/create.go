package jobresource

import (
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	cnt "RemoteDispatchService/constants"

	"go.uber.org/zap"
	"golang.org/x/exp/slices"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
CreateJobResource 檢查 Type 是否為合法的類型且 JobID 是否存在
若以上條件皆成立則在資料庫的 JobResource 資料表中建立一筆 JobResource
若 JobID 與 Type 組合已經存在資料庫，則回傳錯誤

errors:
- 14000000(internal server error)
- 14050000(job not found)
- 14080002(job resource type invalid)
- 14080003(job resource is already exist)
*/
func (m *Method) CreateJobResource(ctx context.Context, input *pb.CreateJobResourceInput) (output *pb.JobResourceInfo, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":  &input,
			"output": &output,
			"error":  &err,
		},
	)

	// check JobResource Type
	// check the resource type is allow
	if !slices.Contains(cnt.JobResourceTypes, input.Type) {
		err = tkErr.New(cCnt.GRPCJobResourceTypeInvalidErr)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("type", input.Type),
		).Error(err.Error())
		return
	}

	// 取得 job 的 資訊
	getJobInput := &pb.GetJobInput{
		ID:     input.JobID,
		TaskID: input.TaskID,
	}
	getJobOutput, getJobErr := rds.GetJob(getJobInput, ctx)
	if getJobErr != nil {
		if e, ok := tkErr.IsError(getJobErr); ok {
			switch e.Code() {
			case cCnt.GRPCJobNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCJobNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "rds.GetJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getJobInput),
		).Error(getJobErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	// 新增migrate紀錄
	createJobResInput := &common.CreateJobResourceInput{
		JobResource: tables.JobResource{
			JobID:    getJobOutput.ID,
			Provider: getJobOutput.Provider,
			Type:     input.Type,
			Status:   cnt.JobResourceStatusPending,
		},
	}
	createJobResOutput, createJobResErr := storages.Use().CreateJobResource(ctx, createJobResInput)
	if createJobResErr != nil {
		if e, ok := tkErr.IsError(createJobResErr); ok {
			switch e.Code() {
			case cnt.StorageJobResourceIsAlreadyExistErrCode:
				return &pb.JobResourceInfo{}, tkErr.New(cCnt.GRPCJobResourceIsAlreadyExistErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CreateJobResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createJobResInput),
		).Error(createJobResErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return m.storage2pb(&createJobResOutput.JobResource), nil
}
