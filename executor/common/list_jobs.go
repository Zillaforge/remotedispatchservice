package common

type (
	ListJobsInput struct {
	}

	ListJobsOutput struct {
		Jobs []Job
	}

	Job struct {
		JobID     string
		JobName   string
		JobStatus string
		StartTime string
		EndTime   string
	}
)
