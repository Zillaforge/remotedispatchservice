package common

import (
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility/querydecoder"
	"time"
)

type CountJobInput struct {
	Where JobJoinTaskWhere
	_     struct{}
}

type CountJobOutput struct {
	Count int64
	_     struct{}
}

type CreateJobInput struct {
	Job tables.Job
	_   struct{}
}

type CreateJobOutput struct {
	Job tables.Job
	_   struct{}
}

type DeleteJobInput struct {
	ID     string
	TaskID string
	_      struct{}
}

type DeleteJobOutput struct {
	_ struct{}
}

type FetchJobByIDInput struct {
	ID string
	_  struct{}
}

type FetchJobByIDOutput struct {
	Job tables.Job
}

type GetJobInput struct {
	ID     string
	TaskID string
	_      struct{}
}

type GetJobOutput struct {
	Job tables.Job
	_   struct{}
}

type ListJobsInput struct {
	Pagination *Pagination
	Where      JobJoinTaskWhere
	_          struct{}
}

type ListJobsOutput struct {
	Jobs []tables.Job
	_    struct{}
}

type JobUpdateInfo struct {
	Extra        *[]byte
	OutputURI    *string
	RefTarget    string
	Status       string
	StartedAt    time.Time
	EndedAt      time.Time
	IsCalculated *bool
	IsDeleted    *bool
	IsTerminated *bool
	_            struct{}
}

type UpdateJobInput struct {
	ID         string
	TaskID     string
	UpdateData *JobUpdateInfo
	_          struct{}
}

// JobJoinTaskWhere ...
type JobJoinTaskWhere struct {
	FlavorID   *string `where:"flavor-id"`
	Namespace  *string `where:"namespace"`
	Provider   *string `where:"provider"`
	ProjectID  *string `where:"project-id"`
	SkeletonID *string `where:"skeleton-id"`
	UserID     *string `where:"user-id"`
	TaskID     *string `where:"task-id"`
	Status     *string `where:"status"`
	IsDeleted  *bool   `where:"is-deleted" prefix:"job"`
	querydecoder.Query
	_ struct{}
}

type JobExtra struct {
	LastCalculatedAt time.Time `json:"last_calculated_at"`
	_                struct{}
}
