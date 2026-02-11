package resource

import (
	cnt "RemoteDispatchService/constants"
	dpCom "RemoteDispatchService/modules/dispatch/common"
	dpPool "RemoteDispatchService/modules/dispatch/pool"
	"RemoteDispatchService/modules/fsmhandler"
	resFSMMod "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/utility"
	"context"
	"fmt"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type DeleteInput struct {
	ResourceID string
	ProjectID  string
	Provider   string
	Type       string
	_          struct{}
}

/*
Delete 啟動一個 Pool Worker 進行 Provider 端檔案或目錄的刪除，
每秒持續監控刪除進度直到刪除完成，
再呼叫 DeleteResource gRPC 來刪除資料庫中 Resource 紀錄。

errors:
- 16000000(internal server error)
- 16020002(type must be dataset or image)
- 16020003(provider type is not supported)
*/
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

	// call the ResourceFSM to transfer state
	if err = fsmhandler.ResourceFSM.Event(ctx, input.ResourceID, resFSMMod.RemoveEvent); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "fsmhandler.ResourceFSM.Event(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", input.ResourceID),
			zap.Any("event", resFSMMod.RemoveEvent),
		).Error(err.Error())
		err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(err)
		return
	}

	// 指派一個 worker 執行
	dpPool.Use().Submit(func() {
		// 隨機取得一個 Rclone RCS Host
		// 注意！注意！注意！需要執行 Sync 與 Get Core Status 指向同一個 Host
		host := rclone.GetRandHost()

		jobID := 0
		switch provider := dpCom.GetProvider(input.Provider).(type) {
		case *dpCom.SFTP:
			switch input.Type {
			case cnt.ResourceTypeDataset:
				// 呼叫 Rclone RCS 刪除指定的目錄
				purgeInput := &rclone.PurgeInput{
					Host:   host,
					FS:     fmt.Sprintf("%s:/", input.Provider),
					Remote: filepath.Join(provider.Path, input.ProjectID, "data", fmt.Sprintf("%s.data", input.ResourceID)),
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
			case cnt.ResourceTypeImage:
				// 呼叫 Rclone RCS 刪除指定 Image
				deleteFileInput := &rclone.DeleteFileInput{
					Host:   host,
					FS:     fmt.Sprintf("%s:/", input.Provider),
					Remote: filepath.Join(provider.Path, input.ProjectID, "images", fmt.Sprintf("%s.image.tar", input.ResourceID)),
					Async:  true,
				}
				deleteOutput, deleteErr := rclone.DeleteFile(ctx, deleteFileInput)
				if deleteErr != nil {
					// 收到 16000000 與 16040000 錯誤代碼皆回傳 Internal Server Error
					zap.L().With(
						zap.String(cnt.Module, "rclone.DeleteFile(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", deleteFileInput),
					).Error(deleteErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr)
					return
				}
				jobID = deleteOutput.JobID
			default:
				// Type 僅支援 dataset 與 image 兩種類型
				err = tkErr.New(cnt.ResourceModuleTypeMustBeDatasetOrImageErr)
				return
			}
		default:
			// Type 僅支援 *dpCom.SFTP 類型
			err = tkErr.New(cnt.ResourceModuleProviderTypeIsNotSupportedErr)
			return
		}

		// 每秒監控檔案搬移進度，並且更新至 memkvdb
		for {
			updateMigrateStatsInput := &UpdateMigrateStatsInput{
				Host:        host,
				ResourceID:  input.ResourceID,
				RcloneJobID: jobID,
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
				deleteResourceProgressInput := &pb.DeleteResourceInput{
					ID: input.ResourceID,
				}
				if deleteResourceProgressErr := rds.DeleteResourceProgress(deleteResourceProgressInput, ctx); deleteResourceProgressErr != nil {
					zap.L().With(
						zap.String(cnt.Module, "rds.DeleteResourceProgress(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", deleteResourceProgressInput),
					).Error(deleteResourceProgressErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr)
					return
				}

				// 呼叫 DeleteResource gRPC function 移除資料庫的 Resource
				deleteResourceInput := &pb.DeleteResourceInput{
					ID: input.ResourceID,
				}
				if deleteResourceErr := rds.DeleteResource(deleteResourceInput, ctx); deleteResourceErr != nil {
					// 收到 16000000 與 16040000 錯誤代碼皆回傳 Internal Server Error
					zap.L().With(
						zap.String(cnt.Controller, "rds.DeleteResource(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", deleteResourceInput),
					).Error(deleteResourceErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(deleteResourceErr)
					return
				}
				// 結束釋放 worker
				return
			}
			time.Sleep(1 * time.Second)
		}
	})
	return err
}
