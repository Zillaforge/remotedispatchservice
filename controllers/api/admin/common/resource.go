package common

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/modules/resource"
	"RemoteDispatchService/modules/resource/image"
	"context"
	"encoding/json"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

type Resource struct {
	ID                string                       `json:"id"`
	Name              string                       `json:"name"`
	Description       string                       `json:"description"`
	Namespace         string                       `json:"namespace"`
	Transferring      []rclone.TransferringStruct  `json:"transferring"`
	PullImageProgress *image.PullImageProgressInfo `json:"pullImageProgress"`
	Provider          string                       `json:"provider"`
	Type              string                       `json:"type"`
	Scheme            string                       `json:"scheme"`
	Status            string                       `json:"status"`
	URI               string                       `json:"uri"`
	ProjectID         string                       `json:"projectId"`
	UserID            string                       `json:"userId"`
	ExpiredAt         string                       `json:"expiredAt,omitempty"`
	LastSyncAt        string                       `json:"lastSyncAt,omitempty"`
	CreatedAt         string                       `json:"createdAt"`
	UpdatedAt         string                       `json:"updatedAt"`
	Capacity          resource.Capacity            `json:"capacity"`
	_                 struct{}
}

type ResourceInterface interface {
	ExtractByProto(ctx context.Context, proto *pb.ResourceInfo)
}

func (r *Resource) ExtractByProto(ctx context.Context, proto *pb.ResourceInfo) {
	if proto == nil {
		return
	}
	r.ID = proto.ID
	r.Name = proto.Name
	r.Description = proto.Description
	r.Namespace = proto.Namespace
	r.ProjectID = proto.ProjectID
	r.Provider = proto.Provider
	r.Scheme = proto.Scheme
	r.Status = proto.Status
	r.Type = proto.Type
	r.URI = proto.URI
	r.UserID = proto.UserID
	if proto.ExpiredAt != nil {
		r.ExpiredAt = *proto.ExpiredAt
	}
	if proto.LastSyncAt != nil {
		r.LastSyncAt = *proto.LastSyncAt
	}
	r.CreatedAt = proto.CreatedAt
	r.UpdatedAt = proto.UpdatedAt
	if proto.Transferring != nil {
		switch proto.TransferringType {
		case cnt.MigrateResourceProgressType:
			getCoreStatsOutput := &rclone.GetCoreStatsOutput{}
			json.Unmarshal(proto.Transferring, getCoreStatsOutput)
			r.Transferring = getCoreStatsOutput.Transferring
		case cnt.PullImageResourceProgressType:
			getCoreStatsOutput := &image.PullImageProgressInfo{}
			json.Unmarshal(proto.Transferring, getCoreStatsOutput)
			r.PullImageProgress = getCoreStatsOutput
		}
	}
	extra := &resource.Extra{}
	json.Unmarshal(proto.Extra, extra)
	r.Capacity = *extra.Capacity
}
