package common

import (
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility/querydecoder"
)

type CountJobResourceUsageInput struct {
	Where JobResourceUsageWhere
	_     struct{}
}

type CountJobResourceUsageOutput struct {
	Count int64
}

type CreateJobResourceUsageInput struct {
	JobResourceUsage tables.JobResourceUsage
	_                struct{}
}

type CreateJobResourceUsageOutput struct {
	JobResourceUsage tables.JobResourceUsage
}

type DeleteJobResourceUsageInput struct {
	JobID string
	_     struct{}
}

type ListJobResourceUsagesInput struct {
	Pagination *Pagination
	Where      JobResourceUsageWhere
	_          struct{}
}

type ListJobResourceUsagesOutput struct {
	JobResourceUsages []tables.JobResourceUsage
}

type JobResourceUsageWhere struct {
	JobID      *string `where:"job-id"`
	ResourceID *string `where:"resource-id"`
	querydecoder.Query
	_ struct{}
}
