package task

import (
	"RemoteDispatchService/storages/tables"
	"encoding/json"
	"time"

	"github.com/Zillaforge/remotedispatchserviceclient/pb"
)

// Method is implement all methods as pb.ModelCRUDControllerServer
type Method struct {
	// Embed UnsafeModelCRUDControllerServer to have mustEmbedUnimplementedModelCRUDControllerServer()
	pb.UnsafeTaskCRUDControllerServer
}

// Verify interface compliance at compile time where appropriate
var _ pb.TaskCRUDControllerServer = (*Method)(nil)

func (m Method) storage2pb(input *tables.Task) (output *pb.TaskInfo) {
	var outputMountPaths, environments = []string{}, []string{}
	json.Unmarshal(input.OutputMountPaths, &outputMountPaths)
	json.Unmarshal(input.Environments, &environments)

	return &pb.TaskInfo{
		ID:               input.ID,
		Name:             input.Name,
		Command:          input.Command,
		Description:      input.Description,
		Environments:     environments,
		FlavorID:         input.FlavorID,
		Namespace:        input.Namespace,
		OutputMountPaths: outputMountPaths,
		Provider:         input.Provider,
		ProjectID:        input.ProjectID,
		SkeletonID:       input.SkeletonID,
		UserID:           input.UserID,
		Webhook:          input.Webhook,
		CreatedAt:        input.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:        input.UpdatedAt.UTC().Format(time.RFC3339),
	}
}
