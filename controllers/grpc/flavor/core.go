package flavor

import (
	"RemoteDispatchService/storages/tables"
	"time"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

// Method is implement all methods as pb.ModelCRUDControllerServer
type Method struct {
	// Embed UnsafeModelCRUDControllerServer to have mustEmbedUnimplementedModelCRUDControllerServer()
	pb.UnsafeFlavorCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.FlavorCRUDControllerServer = (*Method)(nil)

func (m Method) storage2pb(input *tables.Flavor) (output *pb.FlavorInfo) {
	return &pb.FlavorInfo{
		ID:        input.ID,
		Name:      input.Name,
		MetaData:  input.MetaData,
		Provider:  input.Provider,
		CreatedAt: input.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt: input.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
