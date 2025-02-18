package task

import (
	"RemoteDispatchService/storages/tables"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

// Method is implement all methods as pb.ModelCRUDControllerServer
type Method struct {
	// Embed UnsafeModelCRUDControllerServer to have mustEmbedUnimplementedModelCRUDControllerServer()
	pb.UnsafeTaskResourceMountRelationCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.TaskResourceMountRelationCRUDControllerServer = (*Method)(nil)

func (m Method) storage2pb(input *tables.TaskResourceMountRelation) (output *pb.TaskResourceMountRelationInfo) {
	return &pb.TaskResourceMountRelationInfo{
		ID:         input.ID,
		ResourceID: input.ResourceID,
		TaskID:     input.TaskID,
		MountPath:  input.MountPath,
	}
}
