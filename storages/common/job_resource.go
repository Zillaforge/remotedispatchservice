package common

import (
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility/querydecoder"
)

type CountJobResourceInput struct {
	Where JobResourceWhere
	_     struct{}
}

type CountJobResourceOutput struct {
	Count int64
}

type JobResourceWhere struct {
	JobID    *string `where:"job-id"`
	Provider *string `where:"provider"`
	Statue   *string `where:"status"`
	Type     *string `where:"type"`
	querydecoder.Query
	_ struct{}
}

type CreateJobResourceInput struct {
	JobResource tables.JobResource
	_           struct{}
}

type CreateJobResourceOutput struct {
	JobResource tables.JobResource
}

type DeleteJobResourceInput struct {
	DeleteWhere DeleteJobResourceWhere
	_           struct{}
}

type DeleteJobResourceWhere struct {
	ID    string
	JobID string
}

type GetJobResourceInput struct {
	ID string
}

type GetJobResourceOutput struct {
	JobResource tables.JobResource
}

type ListJobResourcesInput struct {
	Pagination *Pagination
	Where      JobResourceWhere
	_          struct{}
}

type ListJobResourcesOutput struct {
	JobResources []tables.JobResource
}

type UpdateJobResourceInput struct {
	ID         string
	UpdateData *JobResourceUpdateInfo
	_          struct{}
}

type JobResourceUpdateInfo struct {
	Status string
	Extra  *[]byte
}
