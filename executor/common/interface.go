package common

import "context"

type JobInterface interface {
	ListJobs(ctx context.Context, input *ListJobsInput) (output *ListJobsOutput, err error)
	CreateJob(ctx context.Context, input *CreateJobInput) (output *CreateJobOutput, err error)
	GetJob(ctx context.Context, input *GetJobInput) (output *GetJobOutput, err error)
	DeleteJob(ctx context.Context, input *DeleteJobInput) (output *DeleteJobOutput, err error)
}
