package common

import (
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility/querydecoder"
)

type CountTaskInput struct {
	Where TaskWhere
}

type CountTaskOutput struct {
	Count int64
}

type CreateTaskInput struct {
	Task tables.Task
	_    struct{}
}

type CreateTaskOutput struct {
	Task tables.Task
}

type DeleteTaskInput struct {
	ID string
	_  struct{}
}

type DeleteTaskOutput struct {
}

type FetchTaskByIDInput struct {
	ID string
	_  struct{}
}

type FetchTaskByIDOutput struct {
	Task tables.Task
}

type GetTaskInput struct {
	ID string
	_  struct{}
}

type GetTaskOutput struct {
	Task tables.Task
}

type ListTasksInput struct {
	Pagination *Pagination
	Where      TaskWhere
	_          struct{}
}

type ListTasksOutput struct {
	Tasks []tables.Task
}

type TaskUpdateInfo struct {
	Command          string
	Description      *string
	Environments     []byte
	OutputMountPaths []byte
	Webhook          string
	IsDeleted        *bool
	_                struct{}
}

type UpdateTaskInput struct {
	ID         string
	UpdateData *TaskUpdateInfo
	_          struct{}
}

type TaskWhere struct {
	FlavorID   *string `where:"flavor-id"`
	Namespace  *string `where:"namespace"`
	Provider   *string `where:"provider"`
	ProjectID  *string `where:"project-id"`
	SkeletonID *string `where:"skeleton-id"`
	UserID     *string `where:"user-id"`
	IsDeleted  *bool   `where:"is-deleted"`
	querydecoder.Query
	_ struct{}
}
