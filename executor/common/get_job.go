package common

type (
	GetJobInput struct {
		JobID int
	}

	GetJobOutput struct {
		JobID     string
		JobName   string
		JobStatus string
		StartTime string
		EndTime   string
	}
)
