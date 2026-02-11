package jobresource

import (
	cnt "RemoteDispatchService/constants"
	dpPool "RemoteDispatchService/modules/dispatch/pool"
	"RemoteDispatchService/modules/fsmhandler"
	jobResFSMMod "RemoteDispatchService/modules/fsmhandler/jobresource"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/utility"
	"context"
	"time"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type MigrateInput struct {
	Name          string
	Namespace     string
	JobID         string
	JobResourceID string
	ProjectID     string
	URI           string
	Type          string
	_             struct{}
}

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

	// call the JobResourceFSM to transfer state
	if err = fsmhandler.JobResourceFSM.Event(ctx, input.JobResourceID, jobResFSMMod.MigrateEvent); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "fsmhandler.JobResourceFSM.Event(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("jobID", input.JobResourceID),
			zap.Any("event", jobResFSMMod.MigrateEvent),
		).Error(err.Error())
		err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(err)
		return
	}

	migrateInfo := _r.migrateMap[MigrateMeta{
		Name:      input.Name,
		Namespace: input.Namespace,
	}]

	// 若 migrateInfo 為 nil 表示該 Namespace 不支援該 Provider 與 Resource 的搬移，則回傳錯誤訊息
	if migrateInfo == nil {
		return tkErr.New(cnt.JobResourceModuleNamespaceDoesNotSupportThisMigrationErr, input.Namespace, input.Name)
	}

	// 隨機取得一個 Rclone RCS Host
	// 注意！注意！注意！需要執行 Sync 與 Get Core Status 指向同一個 Host
	host := rclone.GetRandHost()

	// 指派一個 worker 執行
	dpPool.Use().Submit(func() {
		// 執行目錄搬移操作
		copyInput := &copyInput{
			Host:      host,
			JobID:     input.JobID,
			ProjectID: input.ProjectID,
			URI:       input.URI,
			Type:      input.Type,
			Info:      migrateInfo,
		}
		copyOutput, copyErr := copy(ctx, copyInput)
		if copyErr != nil {
			zap.L().With(
				zap.String(cnt.Module, "copy(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", copyInput),
			).Error(copyErr.Error())
			return
		}

		// 每秒監控檔案搬移進度，並且更新至 memkvdb
		for {
			updateMigrateStatsInput := &UpdateMigrateStatsInput{
				Host:          host,
				JobResourceID: input.JobResourceID,
				RcloneJobID:   copyOutput.JobID,
			}
			updateMigrateStatsOutput, updateMigrateStatsErr := UpdateMigrateStats(ctx, updateMigrateStatsInput)
			if updateMigrateStatsErr != nil {
				zap.L().With(
					zap.String(cnt.Module, "UpdateMigrateStats(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", updateMigrateStatsInput),
				).Error(updateMigrateStatsErr.Error())
				return
			}
			if updateMigrateStatsOutput.Finished {
				// 刪除 memkvdb 內指定 Resource ID 的紀錄
				deleteJobResourceProgressInput := &pb.DeleteJobResourceInput{
					ID: input.JobResourceID,
				}
				if deleteJobResourceProgressErr := rds.DeleteJobResourceProgress(deleteJobResourceProgressInput, ctx); deleteJobResourceProgressErr != nil {
					zap.L().With(
						zap.String(cnt.Module, "rds.DeleteJobResourceProgress(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", deleteJobResourceProgressInput),
					).Error(deleteJobResourceProgressErr.Error())
					return
				}

				if eventErr := fsmhandler.JobResourceFSM.Event(ctx, input.JobResourceID, jobResFSMMod.FinishEvent); eventErr != nil {
					zap.L().With(
						zap.String(cnt.Module, "fsmhandler.JobResourceFSM.Event(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.String("id", input.JobResourceID),
						zap.String("event", jobResFSMMod.FinishEvent),
					).Error(eventErr.Error())
					return
				}
				return
			}
			time.Sleep(1 * time.Second)
		}
	})
	return nil
}
