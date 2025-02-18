package common

const (
	JobPendingState     = "pending"
	JobRunningState     = "running"
	JobCompletedState   = "completed"
	JobFailedState      = "failed"
	JobCanceledState    = "cancelled"
	JobTerminatingState = "terminating"
)

type (
	ResourceInfo struct {
		Type string
		Path string
	}
)
