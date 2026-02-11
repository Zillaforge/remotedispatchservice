package jobresourceusage

import (
	"RemoteDispatchService/storages/tables"

	"github.com/Zillaforge/remotedispatchserviceclient/pb"
)

// Method is implement all methods as pb.ModelCRUDControllerServer
type Method struct {
	// Embed UnsafeModelCRUDControllerServer to have mustEmbedUnimplementedModelCRUDControllerServer()
	pb.UnsafeJobResourceUsageCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.JobResourceUsageCRUDControllerServer = (*Method)(nil)

func (m Method) storage2pb(input *tables.JobResourceUsage) (output *pb.JobResourceUsageInfo) {
	return &pb.JobResourceUsageInfo{
		ID:         input.ID,
		JobID:      input.JobID,
		ResourceID: input.ResourceID,
	}
}
