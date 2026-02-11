package job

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
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type DeleteInput struct {
	JobID     string
	ProjectID string
	Provider  string
	_         struct{}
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

	// 指派一個 worker 執行
	dpPool.Use().Submit(func() {
		// 隨機取得一個 Rclone RCS Host
		// 注意！注意！注意！需要執行 Sync 與 Get Core Status 指向同一個 Host
		host := rclone.GetRandHost()

		jobID := 0
		switch provider := dpCom.GetProvider(input.Provider).(type) {
		case *dpCom.SFTP:
			// 呼叫 Rclone RCS 刪除指定的目錄
			purgeInput := &rclone.PurgeInput{
				Host:   host,
				FS:     fmt.Sprintf("%s:/", input.Provider),
				Remote: filepath.Join(provider.Path, input.ProjectID, "jobs", fmt.Sprintf("%s.job", input.JobID)),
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
		}

		// 每秒監控檔案搬移進度，並且更新至 memkvdb
		for {
			// 呼叫 Rclone RCS 取得指定 JobID 的完成狀態
			getJobStatusInput := &rclone.GetJobStatusInput{
				Host:  host,
				JobID: jobID,
			}
			getJobStatusOutput, getJobStatusErr := rclone.GetJobStatus(ctx, getJobStatusInput)
			if getJobStatusErr != nil {
				zap.L().With(
					zap.String(cnt.Module, "rclone.GetJobStatus(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", getJobStatusInput),
				).Error(getJobStatusErr.Error())
				err = tkErr.New(cnt.ModuleInternalServerErr)
				return
			}

			// 若目錄以刪除完成，則離開迴圈
			if getJobStatusOutput.Finished {
				break
			}
			time.Sleep(1 * time.Second)
		}
	})
	return nil
}
