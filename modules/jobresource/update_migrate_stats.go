package jobresource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type UpdateMigrateStatsInput struct {
	Host          string
	JobResourceID string
	RcloneJobID   int
	_             struct{}
}

type UpdateMigrateStatsOutput struct {
	Finished bool
	_        struct{}
}

func UpdateMigrateStats(ctx context.Context, input *UpdateMigrateStatsInput) (output *UpdateMigrateStatsOutput, err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	// 呼叫 Rclone RCS 取得指定 JobID 的完成狀態
	getJobStatusInput := &rclone.GetJobStatusInput{
		Host:  input.Host,
		JobID: input.RcloneJobID,
	}
	getJobStatusOutput, getJobStatusErr := rclone.GetJobStatus(ctx, getJobStatusInput)
	if getJobStatusErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "rclone.GetJobStatus(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getJobStatusInput),
		).Error(getJobStatusErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}

	// 若檔案已遷移完成，則回傳 Finished = true
	if getJobStatusOutput.Finished {
		return &UpdateMigrateStatsOutput{
			Finished: true,
		}, nil
	}

	// 呼叫 Rclone RCS 取得指定 JobID 的檔案遷移狀態
	getCoreStatsInput := &rclone.GetCoreStatsInput{
		Host:  input.Host,
		Group: fmt.Sprintf("job/%d", input.RcloneJobID),
	}
	getCoreStatsOutput, getCoreStatsErr := rclone.GetCoreStats(ctx, getCoreStatsInput)
	if getCoreStatsErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "rclone.GetJobStatus(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getCoreStatsInput),
		).Error(getCoreStatsErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}

	byteRcloneData, marshalErr := json.Marshal(getCoreStatsOutput)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("v", getCoreStatsOutput),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}

	// 呼叫 SetResourceProgress 更新 memkvdb
	setJobResourceProgressInput := &pb.SetJobResourceProgressInput{
		ID: input.JobResourceID,
		Data: &pb.JobResourceProgressInfo{
			Type: cnt.MigrateResourceProgressType,
			Data: byteRcloneData,
		},
	}
	if setJobResourceProgressErr := rds.SetJobResourceProgress(setJobResourceProgressInput, ctx); setJobResourceProgressErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.SetJobResourceProgress(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", setJobResourceProgressInput),
		).Error(setJobResourceProgressErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}
	return &UpdateMigrateStatsOutput{
		Finished: false,
	}, nil
}
