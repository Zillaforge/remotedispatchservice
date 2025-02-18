package job

import (
	"RemoteDispatchService/storages/tables"
	"time"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

// Method is implement all methods as pb.ModelCRUDControllerServer
type Method struct {
	// Embed UnsafeModelCRUDControllerServer to have mustEmbedUnimplementedModelCRUDControllerServer()
	pb.UnimplementedJobCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.JobCRUDControllerServer = (*Method)(nil)

func (m Method) storage2pb(input *tables.Job) (output *pb.JobInfo) {
	return &pb.JobInfo{
		ID:        input.ID,
		Extra:     input.Extra,
		OutputURI: input.OutputURI,
		Provider:  input.Provider,
		RefTarget: input.RefTarget,
		Status:    input.Status,
		TaskID:    input.TaskID,
		StartedAt: func(t *time.Time) *string {
			if t != nil {
				formatTime := (*t).UTC().Format(time.RFC3339)
				return &formatTime
			}
			return nil
		}(input.StartedAt),
		EndedAt: func(t *time.Time) *string {
			if t != nil {
				formatTime := (*t).UTC().Format(time.RFC3339)
				return &formatTime
			}
			return nil
		}(input.EndedAt),
		CreatedAt:    input.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:    input.UpdatedAt.UTC().Format(time.RFC3339),
		IsCalculated: input.IsCalculated,
		IsDeleted:    input.IsDeleted,
		IsTerminated: input.IsTerminated,
	}
}
