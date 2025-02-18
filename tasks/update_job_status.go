package tasks

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/executor"
	execCom "RemoteDispatchService/executor/common"
	lbmevents "RemoteDispatchService/modules/lbmevents"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/littlebell"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func UpdateJobStatus() (err error) {
	zap.L().Info(fmt.Sprintf("Update all of jobs status from slurm restful api at %s", time.Now().Format(time.RFC3339)))
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	switch providers := mviper.Get("dispatch.providers").(type) {
	case []interface{}:
		for _, provider := range providers {
			switch mapProvider := provider.(type) {
			case map[string]interface{}:
				switch name := mapProvider["name"].(type) {
				case string:
					// 從資料庫中取得當前所有 Jobs
					listJobsInput := &pb.ListInput{
						Limit:  -1,
						Offset: 0,
					}
					listJobsFromDBOutput, listJobsFromDBErr := rds.ListJobs(listJobsInput, ctx)
					if listJobsFromDBErr != nil {
						zap.L().With(
							zap.String(cnt.Controller, "rds.ListJobs(...)"),
							zap.String(cnt.RequestID, requestID),
							zap.Any("input", listJobsInput),
						).Error(listJobsFromDBErr.Error())
						return tkErr.New(cnt.TaskInternalServerErr)
					}

					// 將資料庫的 Jobs 轉成 Map，以 JobID 作為 Key，*pb.JobInfo 作為 Value
					dbJobsMap := make(map[string]*pb.JobInfo)
					for _, job := range listJobsFromDBOutput.Data {
						dbJobsMap[job.ID] = job
					}

					// 利用 executor Module 從 slurm restful api 取得當前所有 jobs 資訊
					provider, ok := executor.GetProvider(name)
					if !ok {
						zap.L().With(
							zap.String(cnt.GRPC, "executor.GetProvider(...)"),
							zap.String(cnt.RequestID, requestID),
							zap.String("provider", name),
						).Error("provider not found")
						return tkErr.New(cnt.TaskInternalServerErr)
					}
					listJobsFromSlurmOutput, listJobsFromSlurmErr := provider.ListJobs(ctx, &execCom.ListJobsInput{})
					if listJobsFromSlurmErr != nil {
						zap.L().With(
							zap.String(cnt.GRPC, "provider.ListJobs(...)"),
							zap.String(cnt.RequestID, requestID),
						).Error(listJobsFromSlurmErr.Error())
						return tkErr.New(cnt.TaskInternalServerErr)
					}

					for _, job := range listJobsFromSlurmOutput.Jobs {
						if _, ok := dbJobsMap[job.JobName]; ok && !strings.HasPrefix(dbJobsMap[job.JobName].Status, job.JobStatus) {
							// 更新 Job 狀態，與當前資料庫狀態不一致者則更新，以 slurm restful api 取得到的狀態為主
							updateJobInput := &pb.UpdateJobInput{
								ID:        job.JobName,
								Status:    job.JobStatus,
								StartedAt: job.StartTime,
							}
							switch job.JobStatus {
							case execCom.JobCanceledState:
								updateJobInput.EndedAt = job.EndTime
							case execCom.JobCompletedState, execCom.JobFailedState:
								updateJobInput.EndedAt = job.EndTime
								// 檢查 Task 的 output_mount_paths 是否有設定，若有設定則建立 type = result 的 Job Resource
								getTaskInput := &pb.GetTaskInput{
									ID: dbJobsMap[job.JobName].TaskID,
								}
								getTaskOutput, getTaskErr := rds.GetTask(getTaskInput, ctx)
								if getTaskErr != nil {
									zap.L().With(
										zap.String(cnt.Controller, "rds.GetTask(...)"),
										zap.String(cnt.RequestID, requestID),
										zap.Any("input", getTaskInput),
									).Error(getTaskErr.Error())
									continue
								}
								if len(getTaskOutput.OutputMountPaths) != 0 &&
									dbJobsMap[job.JobName].OutputURI != nil &&
									*dbJobsMap[job.JobName].OutputURI != "" {
									jobResourceResultID := ""
									createJobResourceInput := &pb.CreateJobResourceInput{
										JobID:  job.JobName,
										TaskID: dbJobsMap[job.JobName].TaskID,
										Type:   cnt.JobResourceTypeResult,
									}
									createJobResourceOutput, createJobResourceErr := rds.CreateJobResource(createJobResourceInput, ctx)
									if createJobResourceErr != nil {
										if e, ok := tkErr.IsError(createJobResourceErr); ok {
											switch e.Code() {
											case cCnt.GRPCJobResourceIsAlreadyExistErrCode:
												// 若錯誤訊息為 14080003(job resource is already exist) 則呼叫getJobResource
												whereCondition := []string{
													fmt.Sprintf("job-id=%s", job.JobName),
													fmt.Sprintf("type=%s", cnt.JobResourceTypeResult),
												}
												listJobResourcesInput := &pb.ListInput{Limit: 100, Where: whereCondition}
												listJobResourcesOutput, listJobResourcesErr := rds.ListJobResources(listJobResourcesInput, ctx)
												if listJobResourcesErr == nil {
													if listJobResourcesOutput.Data[0].Status != cnt.JobResourceStatusPending {
														continue
													}
													jobResourceResultID = listJobResourcesOutput.Data[0].ID
												}
											default:
												continue
											}
										} else {
											zap.L().With(
												zap.String(cnt.Controller, "tkErr.IsError(...)"),
												zap.String(cnt.RequestID, requestID),
											).Error(createJobResourceErr.Error())
											continue
										}
									} else {
										jobResourceResultID = createJobResourceOutput.ID
									}

									// 發送搬移 volumes 從 slurm 回到 RDS
									syncJobResourceInput := &pb.SyncJobResourceInput{
										ID: jobResourceResultID,
									}
									if syncJobResourceErr := rds.SyncJobResource(syncJobResourceInput, ctx); syncJobResourceErr != nil {
										zap.L().With(
											zap.String(cnt.Controller, "rds.SyncJobResource(...)"),
											zap.String(cnt.RequestID, requestID),
											zap.Any("input", syncJobResourceInput),
										).Error(syncJobResourceErr.Error())
										continue
									}
								}
								jobResourceLogID := ""
								// 當 Job 狀態為 Completed 或 Failed 時，皆會建立 type = log 的 Job Resource
								createJobResourceInput := &pb.CreateJobResourceInput{
									JobID: job.JobName,
									Type:  cnt.JobResourceTypeLog,
								}
								createJobResourceOutput, createJobResourceErr := rds.CreateJobResource(createJobResourceInput, ctx)
								if createJobResourceErr != nil {
									if e, ok := tkErr.IsError(createJobResourceErr); ok {
										switch e.Code() {
										case cCnt.GRPCJobResourceIsAlreadyExistErrCode:
											// 若錯誤訊息為 14080003(job resource is already exist) 則繼續往下執行
											whereCondition := []string{
												fmt.Sprintf("job-id=%s", job.JobName),
												fmt.Sprintf("type=%s", cnt.JobResourceTypeLog),
											}
											listJobResourcesInput := &pb.ListInput{Limit: 100, Where: whereCondition}
											listJobResourcesOutput, listJobResourcesErr := rds.ListJobResources(listJobResourcesInput, ctx)
											if listJobResourcesErr == nil {
												if listJobResourcesOutput.Data[0].Status != cnt.JobResourceStatusPending {
													continue
												}
												jobResourceLogID = listJobResourcesOutput.Data[0].ID
											}
										default:
											continue
										}
									} else {
										zap.L().With(
											zap.String(cnt.Controller, "tkErr.IsError(...)"),
											zap.String(cnt.RequestID, requestID),
										).Error(createJobResourceErr.Error())
										continue
									}
								} else {
									jobResourceLogID = createJobResourceOutput.ID
								}

								// 發送搬移 logs 從 slurm 回到 RDS
								syncJobResourceInput := &pb.SyncJobResourceInput{
									ID: jobResourceLogID,
								}
								if syncJobResourceErr := rds.SyncJobResource(syncJobResourceInput, ctx); syncJobResourceErr != nil {
									zap.L().With(
										zap.String(cnt.Controller, "rds.SyncJobResource(...)"),
										zap.String(cnt.RequestID, requestID),
										zap.Any("input", syncJobResourceInput),
									).Error(syncJobResourceErr.Error())
									continue
								}

								// 事件觸發發送給 LBM
								event := &lbmevents.JobCompletedEvent{}
								event.With(lbmevents.JobCompleted{
									TaskID:               getTaskOutput.ID,
									TaskName:             getTaskOutput.Name,
									JobID:                dbJobsMap[job.JobName].ID,
									StartedAt:            job.StartTime,
									EndedAt:              job.EndTime,
									UpdatedAt:            dbJobsMap[job.JobName].UpdatedAt,
									Status:               job.JobStatus,
									AvailabilityDistrict: mviper.GetString("RemoteDispatchService.scopes.availability_district"),
								})
								littlebell.Publish(ctx, &littlebell.LittleBellPublishInput{
									Target: getTaskOutput.UserID,
									Event:  event,
								})
							}
							if _, updateJobErr := rds.UpdateJob(updateJobInput, ctx); updateJobErr != nil {
								zap.L().With(
									zap.String(cnt.Controller, "rds.UpdateJob(...)"),
									zap.String(cnt.RequestID, requestID),
									zap.Any("input", updateJobInput),
								).Error(updateJobErr.Error())
								return tkErr.New(cnt.TaskInternalServerErr)
							}
							// job已經執行完畢，註銷正在使用resource的紀錄
							if job.JobStatus == execCom.JobCompletedState || job.JobStatus == execCom.JobFailedState || job.JobStatus == execCom.JobCanceledState {
								deleteJobResourceUsageInput := &pb.DeleteJobResourceUsageInput{
									JobID: job.JobName,
								}
								if deleteJobResourceUsageErr := rds.DeleteJobResourceUsage(deleteJobResourceUsageInput, ctx); deleteJobResourceUsageErr != nil {
									zap.L().With(
										zap.String(cnt.Controller, "rds.DeleteJobResourceUsage(...)"),
										zap.String(cnt.RequestID, requestID),
										zap.Any("input", deleteJobResourceUsageInput),
									).Error(deleteJobResourceUsageErr.Error())
								}
							}
						}
					}
				}
			}
		}
	}
	return nil
}
