package resource

import (
	cnt "RemoteDispatchService/constants"
	dpCom "RemoteDispatchService/modules/dispatch/common"
	dpPool "RemoteDispatchService/modules/dispatch/pool"
	"RemoteDispatchService/modules/fsmhandler"
	resFSMMod "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/modules/resource/image"
	"RemoteDispatchService/utility"
	"context"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type MigrateInput struct {
	Name       string
	Namespace  string
	ResourceID string
	ProjectID  string
	URI        string
	_          struct{}
}

/*
Migrate 執行檔案或目錄搬遷操作，並且每秒持續監控搬遷進度，
將當前搬遷進度更新至 memkvdb 中，直到搬遷完成。
搬遷完成後系統會將其在 memkvdb 中的紀錄刪除，
若 Resource 來源端為 Image 則會將 Image Tar 檔案也刪除。
最後更新 Resource Capacity 至資料庫 Resource 資料表中的 Extra 欄位。

errors:
- 16000000(internal server error)
- 16020001(uri format %s is invalid)
*/
func Migrate(ctx context.Context, input *MigrateInput) (err error) {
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
	if err = fsmhandler.ResourceFSM.Event(ctx, input.ResourceID, resFSMMod.MigrateEvent); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "fsmhandler.ResourceFSM.Event(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resourceId", input.ResourceID),
			zap.Any("event", resFSMMod.MigrateEvent),
		).Error(err.Error())
		err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(err)
		return
	}

	migrateInfo := _r.migrateMap[MigrateMeta{
		Name:      input.Name,
		Namespace: input.Namespace,
	}]

	// 指派一個 worker 執行
	dpPool.Use().Submit(func() {
		// 隨機取得一個 Rclone RCS Host
		// 注意！注意！注意！需要執行 Sync 與 Get Core Status 指向同一個 Host
		host := rclone.GetRandHost()

		// 執行 Resource 搬移操作
		syncInput := &syncInput{
			Host:       host,
			ResourceID: input.ResourceID,
			ProjectID:  input.ProjectID,
			URI:        input.URI,
			Info:       migrateInfo,
		}
		syncOutput, syncErr := sync(ctx, syncInput)
		if syncErr != nil {
			// 切換狀態(migrating -> failed)
			if eventErr := fsmhandler.ResourceFSM.Event(ctx, input.ResourceID, resFSMMod.ErrorEvent); eventErr != nil {
				zap.L().With(
					zap.String(cnt.Module, "fsmhandler.ResourceFSM.Event(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.String("id", input.ResourceID),
					zap.String("event", resFSMMod.ErrorEvent),
				).Error(eventErr.Error())
				err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(eventErr)
				return
			}
			// 收到 16020003 與 16020005 錯誤代碼皆回傳 Internal Server Error
			if e, ok := tkErr.IsError(syncErr); ok {
				switch e.Code() {
				case cnt.ResourceModuleURIFormatIsInvalidErrCode:
					err = tkErr.New(cnt.ResourceModuleURIFormatIsInvalidErr)
					return
				}
			}
			zap.L().With(
				zap.String(cnt.Module, "sync(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", syncInput),
			).Error(syncErr.Error())
			err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(syncErr)

			return
		}

		// 每秒監控檔案搬移進度，並且更新至 memkvdb
		for {
			updateMigrateStatsInput := &UpdateMigrateStatsInput{
				Host:        host,
				ResourceID:  input.ResourceID,
				RcloneJobID: syncOutput.JobID,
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

				// 更新 Resource 資料表的 last_sync_at 欄位
				updateResourceInput := &pb.UpdateResourceInput{
					ID:         input.ResourceID,
					LastSyncAt: time.Now().Format(time.RFC3339),
				}
				if _, updateResourceErr := rds.UpdateResource(updateResourceInput, ctx); updateResourceErr != nil {
					zap.L().With(
						zap.String(cnt.Module, "rds.UpdateResource(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", updateResourceInput),
					).Error(updateResourceErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr)
					return
				}

				// 若是 Image 則，完成上傳後刪除 RDS 端 Image Tar File
				if syncOutput.IsImage {
					deleteTarFileInput := &image.DeleteTarFileInput{
						Path: filepath.Join(syncOutput.ImageDirectory, input.ResourceID),
					}
					if deleteTarFileErr := image.DeleteTarFile(ctx, deleteTarFileInput); deleteTarFileErr != nil {
						zap.L().With(
							zap.String(cnt.Module, "DeleteTarFile(...)"),
							zap.String(cnt.RequestID, requestID),
							zap.Any("input", deleteTarFileInput),
						).Error(deleteTarFileErr.Error())
						err = tkErr.New(cnt.ModuleInternalServerErr)
						return
					}
				} else {
					// 若不是搬移 Image 則更新 Resource Capacity
					switch provider := migrateInfo.Destination.(type) {
					case *dpCom.SFTP:
						updateCapacityInput := &UpdateCapacityInput{
							ResourceID: input.ResourceID,
							ProjectID:  input.ProjectID,
							RootPath:   provider.Path,
							Provider:   provider.Name,
						}
						if updateCapacityErr := UpdateCapacity(ctx, updateCapacityInput); updateCapacityErr != nil {
							zap.L().With(
								zap.String(cnt.Controller, "resMod.UpdateCapacity(...)"),
								zap.String(cnt.RequestID, requestID),
								zap.Any("input", updateCapacityInput),
							).Error(updateCapacityErr.Error())
							err = tkErr.New(cnt.ModuleInternalServerErr)
							return
						}
					}
				}

				// 切換狀態(migrating -> finished)
				if eventErr := fsmhandler.ResourceFSM.Event(ctx, input.ResourceID, resFSMMod.FinishEvent); eventErr != nil {
					zap.L().With(
						zap.String(cnt.Module, "fsmhandler.ResourceFSM.Event(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.String("id", input.ResourceID),
						zap.String("event", resFSMMod.FinishEvent),
					).Error(eventErr.Error())
					err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(eventErr)
					return
				}
				// 結束釋放 worker
				return
			}
			time.Sleep(1 * time.Second)
		}
	})
	return nil
}
