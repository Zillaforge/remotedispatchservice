package common

import "context"

// Operations ...
type Operations interface {
	ResourceCRUDInterface
	FlavorCRUDInterface
	SkeletonCRUDInterface
	JobCRUDInterface
	TaskCRUDInterface
	TaskResourceMountRelationCRUDInterface
	JobResourceUsageInterface
	JobResourceCRUDInterface
}

type ResourceCRUDInterface interface {
	CountResource(ctx context.Context, input *CountResourceInput) (output *CountResourceOutput, err error)

	/*
		CreateResource 在資料庫的 Resource 資料表中建立一筆 Resource

		errors:
		- 15000000(internal server error)
	*/
	CreateResource(ctx context.Context, input *CreateResourceInput) (output *CreateResourceOutput, err error)

	/*
		DeleteResource 刪除資料庫中指定 Resource 紀錄

		errors:
		- 15000000(internal server error)
		- 15000001(resource in use by task)
	*/
	DeleteResource(ctx context.Context, input *DeleteResourceInput) (err error)

	/*
		GetResource 從資料庫中查詢指定 ID 的 Resource 資訊並回傳

		errors:
		- 15000000(internal server error)
		- 15000002(resource not found)
	*/
	GetResource(ctx context.Context, input *GetResourceInput) (output *GetResourceOutput, err error)
	ListResources(ctx context.Context, input *ListResourcesInput) (output *ListResourcesOutput, err error)
	UpdateResource(ctx context.Context, input *UpdateResourceInput) (err error)
}
type FlavorCRUDInterface interface {
	CountFlavor(ctx context.Context, input *CountFlavorInput) (output *CountFlavorOutput, err error)
	CreateFlavor(ctx context.Context, input *CreateFlavorInput) (output *CreateFlavorOutput, err error)
	DeleteFlavor(ctx context.Context, input *DeleteFlavorInput) (err error)
	GetFlavor(ctx context.Context, input *GetFlavorInput) (output *GetFlavorOutput, err error)
	ListFlavors(ctx context.Context, input *ListFlavorsInput) (output *ListFlavorsOutput, err error)
	UpdateFlavor(ctx context.Context, input *UpdateFlavorInput) (err error)
}

type SkeletonCRUDInterface interface {
	CountSkeleton(ctx context.Context, input *CountSkeletonInput) (output *CountSkeletonOutput, err error)
	CreateSkeleton(ctx context.Context, input *CreateSkeletonInput) (output *CreateSkeletonOutput, err error)
	DeleteSkeleton(ctx context.Context, input *DeleteSkeletonInput) (err error)
	GetSkeleton(ctx context.Context, input *GetSkeletonInput) (output *GetSkeletonOutput, err error)
	ListSkeletons(ctx context.Context, input *ListSkeletonsInput) (output *ListSkeletonsOutput, err error)
	UpdateSkeleton(ctx context.Context, input *UpdateSkeletonInput) (err error)
}

type JobCRUDInterface interface {
	/*
		CountJob 查詢資料庫並且回傳滿足指定條件的 Jobs 筆數

		errors:
		- 15000000(internal server error)
	*/
	CountJob(ctx context.Context, input *CountJobInput) (output *CountJobOutput, err error)

	/*
		CreateJob 在資料庫的 Job 資料表中建立一筆新的 Job

		errors:
		- 15000000(internal server error)
	*/
	CreateJob(ctx context.Context, input *CreateJobInput) (output *CreateJobOutput, err error)

	/*
		DeleteJob 在資料庫中刪除指定 ID 的 Job

		errors:
		- 15000000(internal server error)
	*/
	DeleteJob(ctx context.Context, input *DeleteJobInput) (err error)

	/*
		GetJob 在資料庫取得指定 ID 的 Job 資訊

		errors:
		- 15000000(internal server error)
		- 15000007(job not found)
	*/
	GetJob(ctx context.Context, input *GetJobInput) (output *GetJobOutput, err error)

	/*
		ListJobs 查詢資料庫並且回傳滿足條件的 Job 資訊

		errors:
		- 15000000(internal server error)
	*/
	ListJobs(ctx context.Context, input *ListJobsInput) (output *ListJobsOutput, err error)

	/*
		UpdateJob 在資料庫中針對某筆 Job 更新其資訊

		errors:
		- 15000000(internal server error)
	*/
	UpdateJob(ctx context.Context, input *UpdateJobInput) (err error)
}

type TaskCRUDInterface interface {
	/*
		CountTask 查詢資料庫並且回傳滿足指定條件的 Tasks 筆數

		errors:
		- 15000000(internal server error)
	*/
	CountTask(ctx context.Context, input *CountTaskInput) (output *CountTaskOutput, err error)

	/*
		CreateTask 在資料庫中建立一筆 Task

		errors:
		- 15000000(internal server error)
	*/
	CreateTask(ctx context.Context, input *CreateTaskInput) (output *CreateTaskOutput, err error)

	/*
		DeleteTask 在資料庫中刪除指定 ID 的 Task

		errors:
		- 15000000(internal server error)
	*/
	DeleteTask(ctx context.Context, input *DeleteTaskInput) (err error)

	/*
		GetTask 在資料庫取得指定 ID 的 Task 資訊

		errors:
		- 15000000(internal server error)
		- 15000008(task not found)
	*/
	GetTask(ctx context.Context, input *GetTaskInput) (output *GetTaskOutput, err error)

	/*
		ListTasks 查詢資料庫並且回傳滿足條件的 Task 資訊

		errors:
		- 15000000(internal server error)
	*/
	ListTasks(ctx context.Context, input *ListTasksInput) (output *ListTasksOutput, err error)

	/*
		UpdateTask 在資料庫中針對某筆 Task 更新其資訊

		errors:
		- 15000000(internal server error)
	*/
	UpdateTask(ctx context.Context, input *UpdateTaskInput) (err error)

	/*
		GetTaskDetail 在資料庫中將 Skeleton, Flavor, TaskResourceMountRelations 與 Task 資料表進行 JOIN，
		並將指定 ID 的 Task 與其相關資訊一併回傳

		errors:
		- 15000000(internal server error)
		- 15000008(task not found)
	*/
	GetTaskDetail(ctx context.Context, input *GetTaskInput) (output *GetTaskOutput, err error)
}

type TaskResourceMountRelationCRUDInterface interface {
	/*
		CreateTaskResourceMountRelation 在資料庫建立一筆 Task REsource Mount Relation

		errors:
		- 15000000(internal server error)
	*/
	CreateTaskResourceMountRelation(ctx context.Context, input *CreateTaskResourceMountRelationInput) (output *CreateTaskResourceMountRelationOutput, err error)

	/*
		DeleteTaskResourceMountRelation 在資料庫刪除指定 ID 的 Task REsource Mount Relation，
		若 ID 不存在，則不回傳錯誤訊息

		errors:
		- 15000000(internal server error)
	*/
	DeleteTaskResourceMountRelation(ctx context.Context, input *DeleteTaskResourceMountRelationInput) (err error)
}

type JobResourceUsageInterface interface {
	CountJobResourceUsage(ctx context.Context, input *CountJobResourceUsageInput) (output *CountJobResourceUsageOutput, err error)
	CreateJobResourceUsage(ctx context.Context, input *CreateJobResourceUsageInput) (output *CreateJobResourceUsageOutput, err error)
	DeleteJobResourceUsage(ctx context.Context, input *DeleteJobResourceUsageInput) (err error)
	ListJobResourceUsages(ctx context.Context, input *ListJobResourceUsagesInput) (output *ListJobResourceUsagesOutput, err error)
}

type JobResourceCRUDInterface interface {
	CountJobResource(ctx context.Context, input *CountJobResourceInput) (output *CountJobResourceOutput, err error)

	/*
		CreateJobResource 在資料庫的 JobResource 資料表中建立一筆新的 JobResource，
		若 JobID 與 Type 組合已經存在，則回傳 job resource is already exist 錯誤訊息。

		errors:
		- 15000000(internal server error)
		- 15000010(job resource is already exist)
	*/
	CreateJobResource(ctx context.Context, input *CreateJobResourceInput) (output *CreateJobResourceOutput, err error)
	DeleteJobResource(ctx context.Context, input *DeleteJobResourceInput) (err error)
	GetJobResource(ctx context.Context, input *GetJobResourceInput) (output *GetJobResourceOutput, err error)
	ListJobResources(ctx context.Context, input *ListJobResourcesInput) (output *ListJobResourcesOutput, err error)
	UpdateJobResource(ctx context.Context, input *UpdateJobResourceInput) (err error)
}
