package skeleton

import (
	"RemoteDispatchService/storages/tables"
	"time"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

// Method is implement all methods as pb.SkeletonCRUDControllerServer
type Method struct {
	// Embed UnsafeSkeletonCRUDControllerServer to have mustEmbedUnimplementedSkeletonCRUDControllerServer()
	pb.UnsafeSkeletonCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.SkeletonCRUDControllerServer = (*Method)(nil)

func (m Method) storage2pb(input *tables.Skeleton) (output *pb.SkeletonInfo) {
	return &pb.SkeletonInfo{
		ID:          input.ID,
		Name:        input.Name,
		Description: input.Description,
		Type:        input.Type,
		Source:      input.Source,
		Enable:      input.Enable,
		CreatedAt:   input.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:   input.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
