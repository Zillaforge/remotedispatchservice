package jobresource

import (
	cnt "RemoteDispatchService/constants"
	dpCom "RemoteDispatchService/modules/dispatch/common"
	dpPool "RemoteDispatchService/modules/dispatch/pool"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/utility"
	"context"
	"fmt"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type DeleteInput struct {
	JobID         string
	JobResourceID string
	ProjectID     string
	Provider      string
	Type          string
	_             struct{}
}

func Delete(ctx context.Context, input *DeleteInput) (err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})

	// TODO: 切換狀態

	// 指派一個 worker 執行
	dpPool.Use().Submit(func() {
		// 隨機取得一個 Rclone RCS Host
		// 注意！注意！注意！需要執行 Sync 與 Get Core Status 指向同一個 Host
		host := rclone.GetRandHost()

		jobID := 0
		switch provider := dpCom.GetProvider(input.Provider).(type) {
		case *dpCom.SFTP:
			switch input.Type {
			case cnt.JobResourceTypeLog:
				// 呼叫 Rclone RCS 刪除指定的目錄
				purgeInput := &rclone.PurgeInput{
					Host:   host,
					FS:     fmt.Sprintf("%s:/", input.Provider),
					Remote: filepath.Join(provider.Path, input.ProjectID, "jobs", fmt.Sprintf("%s.job", input.JobID), "logs"),
					Async:  true,
				}
				purgeOutput, purgeErr := rclone.Purge(ctx, purgeInput)
				if purgeErr != nil {
					// 收到 16000000 與 16040000 錯誤代碼皆回傳 Internal Server Error
					zap.L().With(
						zap.String(cnt.Module, "rclone.Purge(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", purgeInput),
					).Error(purgeErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr)
					return
				}
				jobID = purgeOutput.JobID
			case cnt.JobResourceTypeResult:
				// 呼叫 Rclone RCS 刪除指定的目錄
				purgeInput := &rclone.PurgeInput{
					Host:   host,
					FS:     fmt.Sprintf("%s:/", input.Provider),
					Remote: filepath.Join(provider.Path, input.ProjectID, "jobs", fmt.Sprintf("%s.job", input.JobID), "volumes"),
					Async:  true,
				}
				purgeOutput, purgeErr := rclone.Purge(ctx, purgeInput)
				if purgeErr != nil {
					// 收到 16000000 與 16040000 錯誤代碼皆回傳 Internal Server Error
					zap.L().With(
						zap.String(cnt.Module, "rclone.Purge(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", purgeInput),
					).Error(purgeErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr)
					return
				}
				jobID = purgeOutput.JobID
			default:
				// Type 僅支援 log 與 result 兩種類型
				err = tkErr.New(cnt.JobResourceModuleTypeMustBeLogOrResultErr)
				return
			}
		}

		// 每秒監控檔案搬移進度，並且更新至 memkvdb
		for {
			updateMigrateStatsInput := &UpdateMigrateStatsInput{
				Host:          host,
				JobResourceID: input.JobResourceID,
				RcloneJobID:   jobID,
			}
			updateMigrateStatsOutput, updateMigrateStatsErr := UpdateMigrateStats(ctx, updateMigrateStatsInput)
			if updateMigrateStatsErr != nil {
				zap.L().With(
					zap.String(cnt.Module, "UpdateMigrateStats(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", updateMigrateStatsInput),
				).Error(updateMigrateStatsErr.Error())
				err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(updateMigrateStatsErr)
				return
			}
			if updateMigrateStatsOutput.Finished {
				// 刪除 memkvdb 內指定 Resource ID 的紀錄
				deleteJobResourceProgressInput := &pb.DeleteJobResourceInput{
					ID:    input.JobResourceID,
					JobID: input.JobID,
				}
				if deleteJobResourceProgressErr := rds.DeleteJobResourceProgress(deleteJobResourceProgressInput, ctx); deleteJobResourceProgressErr != nil {
					zap.L().With(
						zap.String(cnt.Module, "rds.DeleteJobResourceProgress(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", deleteJobResourceProgressInput),
					).Error(deleteJobResourceProgressErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr)
					return
				}

				// 呼叫 DeleteJobResource gRPC function 移除資料庫的 Resource
				deleteJobResourceInput := &pb.DeleteJobResourceInput{
					ID: input.JobResourceID,
				}
				if deleteJobResourceErr := rds.DeleteJobResource(deleteJobResourceInput, ctx); deleteJobResourceErr != nil {
					// 收到 16000000 與 16040000 錯誤代碼皆回傳 Internal Server Error
					zap.L().With(
						zap.String(cnt.Controller, "rds.DeleteJobResource(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", deleteJobResourceInput),
					).Error(deleteJobResourceErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(deleteJobResourceErr)
					return
				}
				break
			}
			time.Sleep(1 * time.Second)
		}
	})
	return nil
}
