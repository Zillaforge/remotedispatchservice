package common

import (
	"context"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

type Task struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Command          string   `json:"command"`
	Description      string   `json:"description"`
	Environments     []string `json:"environments"`
	FlavorID         string   `json:"flavorId"`
	Namespace        string   `json:"namespace"`
	OutputMountPaths []string `json:"outputMountPaths"`
	Provider         string   `json:"provider"`
	ProjectID        string   `json:"projectId"`
	SkeletonID       string   `json:"skeletonId"`
	UserID           string   `json:"userId"`
	Webhook          string   `json:"webhook"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedAt        string   `json:"updatedAt"`
	IsDeleted        bool     `json:"isDeleted"`
	_                struct{}
}

type TaskInterface interface {
	ExtractByProto(ctx context.Context, proto *pb.TaskInfo)
}

func (r *Task) ExtractByProto(ctx context.Context, proto *pb.TaskInfo) {
	if proto == nil {
		return
	}
	r.ID = proto.ID
	r.Name = proto.Name
	r.Command = proto.Command
	r.Description = proto.Description
	r.Environments = proto.Environments
	r.FlavorID = proto.FlavorID
	r.Namespace = proto.Namespace
	r.OutputMountPaths = proto.OutputMountPaths
	r.Provider = proto.Provider
	r.ProjectID = proto.ProjectID
	r.SkeletonID = proto.SkeletonID
	r.UserID = proto.UserID
	r.Webhook = proto.Webhook
	r.CreatedAt = proto.CreatedAt
	r.UpdatedAt = proto.UpdatedAt
	r.IsDeleted = proto.IsDeleted
}
