package tasks

import (
	cnt "RemoteDispatchService/constants"
	execCom "RemoteDispatchService/executor/common"
	storCom "RemoteDispatchService/storages/common"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"github.com/Zillaforge/meteringtoolkits/metering"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type flavorInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	CPUsPerTask int    `json:"cpus_per_task"`
	GPUsPerNode int    `json:"gpus_per_node"`
	MemPerCPU   int    `json:"memory_per_cpu"`
	Nodes       string `json:"nodes"`
	Partition   string `json:"partition"`
	_           struct{}
}

type taskInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	_    struct{}
}

func JobMetering() (err error) {
	current := time.Now()
	zap.L().Info(fmt.Sprintf("calculating all of jobs at %s", current.Format(time.RFC3339)))
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// 計算使用量並產生費用
	listJobsInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
	}
	listJobsOutput, listJobsErr := rds.ListJobs(listJobsInput, ctx)
	if listJobsErr != nil {
		zap.L().With(
			zap.String(cnt.Task, "rds.ListJobs(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listJobsInput),
		).Error(listJobsErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}

	for _, job := range listJobsOutput.Data {
		if !job.IsCalculated {
			// 結束時間預設為當前時間
			endTime := current

			// 透過 GetTask 取得 ProjectID 與 UserID
			getTaskInput := &pb.GetTaskInput{
				ID: job.TaskID,
			}
			getTaskOutput, getTaskErr := rds.GetTask(getTaskInput, ctx)
			if getTaskErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "rds.GetTask(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", getTaskInput),
				).Error(getTaskErr.Error())
				continue
			}

			// 取得上次計價時間
			extra := &storCom.JobExtra{}
			if unmarshalErr := json.Unmarshal(job.Extra, extra); unmarshalErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "json.Unmarshal(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.String("data", string(job.Extra)),
				).Error(unmarshalErr.Error())
				continue
			}

			// 指定要被更新的 Job 與此次更新時間
			updateJobInput := &pb.UpdateJobInput{
				ID: job.ID,
				Extra: func(input time.Time) (output []byte) {
					extra := &storCom.JobExtra{
						LastCalculatedAt: current,
					}
					marshalOutput, marshalErr := json.Marshal(extra)
					if marshalErr != nil {
						zap.L().With(
							zap.String(cnt.Task, "json.Marshal(...)"),
							zap.String(cnt.RequestID, requestID),
							zap.Any("v", extra),
						).Error(marshalErr.Error())
						return job.Extra
					}
					return marshalOutput
				}(current),
			}

			switch job.Status {
			case execCom.JobCompletedState,
				execCom.JobFailedState,
				execCom.JobCanceledState:

				// 結束時間更改為 job 結束時間
				if job.EndedAt != nil {
					parseOutput, parseErr := time.Parse(time.RFC3339, *job.EndedAt)
					if parseErr != nil {
						zap.L().With(
							zap.String(cnt.Task, "time.Parse(...)"),
							zap.String(cnt.RequestID, requestID),
							zap.String("value", *job.EndedAt),
						).Error(parseErr.Error())
						continue
					}
					endTime = parseOutput
				}

				// 將 Job 的狀態由 false -> true
				updateJobInput.IsCalculated = func(input bool) *bool {
					return &input
				}(true)
			}

			// 更新 Job
			if _, updateJobErr := rds.UpdateJob(updateJobInput, ctx); updateJobErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "rds.UpdateJob(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", updateJobInput),
				).Error(updateJobErr.Error())
				continue
			}

			// 發送用量資料到 Metering Service
			publishInput := &metering.PublishInput{
				Exchange:   mviper.GetString("RemoteDispatchServiceScheduler.tasks.job_metering.metering_service.exchange"),
				RoutingKey: mviper.GetString("RemoteDispatchServiceScheduler.tasks.job_metering.metering_service.routing_key"),
				Body: metering.PublishBody{
					AvailabilityDistrict: mviper.GetString("RemoteDispatchService.scopes.availability_district"),
					Service:              cnt.Name,
					ProjectID:            getTaskOutput.ProjectID,
					UserID:               getTaskOutput.UserID,
					ResourceType:         "job",
					ResourceID:           job.ID,
					ResourceName:         getTaskOutput.Name,
					RecordTime:           time.Now(),
					StartTime:            extra.LastCalculatedAt,
					EndTime:              endTime,
					Extra: map[string]interface{}{
						"provider": getTaskOutput.Provider,
						"flavor": func(input string) (output interface{}) {
							getFlavorInput := &pb.GetFlavorInput{
								ID: input,
							}
							getFlavorOutput, getFlavorErr := rds.GetFlavor(getFlavorInput, ctx)
							if getFlavorErr != nil {
								zap.L().With(
									zap.String(cnt.Task, "rds.GetFlavor(...)"),
									zap.String(cnt.RequestID, requestID),
									zap.Any("input", getFlavorInput),
								).Error(getFlavorErr.Error())
								return nil
							}
							fi := &flavorInfo{
								ID:   input,
								Name: getFlavorOutput.Name,
							}
							if unmarshalErr := json.Unmarshal(getFlavorOutput.MetaData, fi); unmarshalErr != nil {
								zap.L().With(
									zap.String(cnt.Task, "json.Unmarshal(...)"),
									zap.String(cnt.RequestID, requestID),
									zap.String("data", string(getFlavorOutput.MetaData)),
								).Error(unmarshalErr.Error())
								return nil
							}
							return fi
						}(getTaskOutput.FlavorID),
						"task": &taskInfo{
							ID:   getTaskOutput.ID,
							Name: getTaskOutput.Name,
						},
					},
				},
			}

			// 計算運行時間
			duration := endTime.Sub(extra.LastCalculatedAt)
			if duration < time.Second {
				publishInput.Body.Value = uint64(duration.Milliseconds())
				publishInput.Body.Unit = metering.MillisecondUnit
			} else {
				publishInput.Body.Value = uint64(duration.Seconds())
				publishInput.Body.Unit = metering.SecondUnit
			}

			if publishErr := metering.Publish(ctx, publishInput); publishErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "metering.Publish(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", publishInput),
				).Error(publishErr.Error())
				continue
			}
		}
	}
	return nil
}
