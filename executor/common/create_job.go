package common

type (
	CreateJobInput struct {
		JobID      string
		SkeletonID string
		FlavorID   string
		TaskID     string
	}

	CreateJobOutput struct {
		JobID     string
		JobStatus string
		Command   string
	}
)
