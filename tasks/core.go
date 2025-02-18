package tasks

import (
	cnt "RemoteDispatchService/constants"
	"fmt"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/scheduler"
)

const (
	ignoreTasks = "off"
)

type Task struct {
	/*
		Explanation:
			CronKey => The key in yaml, basically is the name of scheduler task.
			JobFunc => The main task corresponding to "CronKey".
			JobName => For log use.
			Execute => Does the task need to execute ahead of the scheduler trigger it.
	*/
	CronKey string
	JobFunc func() error
	JobName string
	Execute bool
}

var TaskList = []Task{
	// 定期同步 memkvdb 中的 Resources
	{
		CronKey: "RemoteDispatchServiceScheduler.tasks.sync_resources.cron_expression",
		JobFunc: SyncResources,
		JobName: "SyncResources",
		Execute: true,
	},
	// 定期檢查 ExpiredAt of Resources
	{
		CronKey: "RemoteDispatchServiceScheduler.tasks.check_resource_expired.cron_expression",
		JobFunc: CheckResourceExpired,
		JobName: "CheckResourceExpired",
		Execute: true,
	},
	// 定期同步 Capacities
	{
		CronKey: "RemoteDispatchServiceScheduler.tasks.sync_capacity.cron_expression",
		JobFunc: SyncCapacities,
		JobName: "SyncCapacities",
		Execute: true,
	},
	// 定期更新 Job Status
	{
		CronKey: "RemoteDispatchServiceScheduler.tasks.update_job_status.cron_expression",
		JobFunc: UpdateJobStatus,
		JobName: "UpdateJobStatus",
		Execute: true,
	},
	// 定期對 Job 計量
	{
		CronKey: "RemoteDispatchServiceScheduler.tasks.job_metering.cron_expression",
		JobFunc: JobMetering,
		JobName: "JobMetering",
		Execute: true,
	},
	// 定期對 Resource 計量
	{
		CronKey: "RemoteDispatchServiceScheduler.tasks.resource_metering.cron_expression",
		JobFunc: ResourceMetering,
		JobName: "ResourceMetering",
		Execute: true,
	},
	// 清除 Providers 端已經不存在資料庫中的目錄與檔案
	{
		CronKey: "RemoteDispatchServiceScheduler.tasks.delete_garbages_in_providers.cron_expression",
		JobFunc: DeleteGarbagesInProviders,
		JobName: "DeleteGarbagesInProviders",
		Execute: false,
	},
}

func InitSchedulerTasks() {
	for _, taskInfo := range TaskList {
		// If cron expression gets "off" meaning don't need to set up that schedule job
		if cronExpression := mviper.GetString(taskInfo.CronKey); cronExpression == ignoreTasks {
			zap.L().With(zap.String(cnt.Task, taskInfo.JobName)).Info("Task Ignore")
			continue
		}

		task := scheduler.CreateSchedulerV2(mviper.GetString(taskInfo.CronKey))
		if err := task.Time().Do(taskInfo.JobFunc); err != nil {
			panic(fmt.Sprintf(
				"start %s(cronExp: %s) failed: %s",
				taskInfo.JobName,
				mviper.GetString(taskInfo.CronKey),
				err.Error()))
		}
		task.Start()
		// Execute the job ahead of scheduler triggered
		if taskInfo.Execute {
			taskInfo.JobFunc()
		}
	}
}
