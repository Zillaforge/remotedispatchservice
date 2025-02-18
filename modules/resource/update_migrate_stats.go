package resource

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
)

type UpdateMigrateStatsInput struct {
	Host        string
	ResourceID  string
	RcloneJobID int
	_           struct{}
}

type UpdateMigrateStatsOutput struct {
	Finished bool
	_        struct{}
}

/*
UpdateMigrateStats 確認當前 Rclone 搬遷任務是否完成，若尚未完成則將其進度更新至 memkvdb。

errors:
- 16000000(internal server error)
*/
func UpdateMigrateStats(ctx context.Context, input *UpdateMigrateStatsInput) (output *UpdateMigrateStatsOutput, err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	// 過於頻繁呼叫 UpdateMigrateStats，因此不記錄 traces
	// ctx, f := tracer.StartWithContext(
	// 	ctx,
	// 	tkUtils.NameOfFunction().String(),
	// )
	// defer f(tracer.Attributes{
	// 	"input":  &input,
	// 	"output": &output,
	// 	"err":    &err,
	// })

	// 呼叫 Rclone RCS API 取得指定 RcloneJobID 的檔案搬遷進度
	getCoreStatsInput := &rclone.GetCoreStatsInput{
		Host:  input.Host,
		Group: fmt.Sprintf("job/%d", input.RcloneJobID),
	}
	getCoreStatsOutput, getCoreStatsErr := rclone.GetCoreStats(ctx, getCoreStatsInput)
	// 收到 16000000 與 16040000 錯誤代碼皆回傳 Internal Server Error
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
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(marshalErr)
	}

	// 呼叫 SetResourceProgress 更新 memkvdb
	setResourceProgressInput := &pb.SetResourceProgressInput{
		ID: input.ResourceID,
		Data: &pb.ResourceProgressInfo{
			Type: cnt.MigrateResourceProgressType,
			Data: byteRcloneData,
		},
	}
	if setResourceProgressErr := rds.SetResourceProgress(setResourceProgressInput, ctx); setResourceProgressErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.SetResourceProgress(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", setResourceProgressInput),
		).Error(setResourceProgressErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}

	// 呼叫 Rclone RCS API 取得指定 RcloneJobID 的完成狀態
	getJobStatusInput := &rclone.GetJobStatusInput{
		Host:  input.Host,
		JobID: input.RcloneJobID,
	}
	getJobStatusOutput, getJobStatusErr := rclone.GetJobStatus(ctx, getJobStatusInput)
	// 收到 16000000 與 16040000 錯誤代碼皆回傳 Internal Server Error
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

	return &UpdateMigrateStatsOutput{
		Finished: false,
	}, nil
}
