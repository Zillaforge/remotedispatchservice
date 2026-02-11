package jobresource

import (
	"RemoteDispatchService/storages/tables"
	"time"

	"github.com/Zillaforge/remotedispatchserviceclient/pb"
)

// Method is implement all methods as pb.UnsafeJobResourceCRUDControllerServer
type Method struct {
	// Embed UnsafeJobResourceCRUDControllerServer to have mustEmbedUnimplementedJobResourceCRUDControllerServer()
	pb.UnsafeJobResourceCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.JobResourceCRUDControllerServer = (*Method)(nil)

func (m Method) storage2pb(input *tables.JobResource) (output *pb.JobResourceInfo) {
	return &pb.JobResourceInfo{
		ID:        input.ID,
		Extra:     input.Extra,
		JobID:     input.JobID,
		Provider:  input.Provider,
		Status:    input.Status,
		Type:      input.Type,
		CreatedAt: input.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: input.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
