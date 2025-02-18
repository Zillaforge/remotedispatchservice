package common

import (
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

type Skeleton struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Source      string `json:"source"`
	Enable      bool   `json:"enable"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
	_           struct{}
}

type SkeletonInterface interface {
	ExtractByProto(proto *pb.SkeletonInfo)
}

func (s *Skeleton) ExtractByProto(proto *pb.SkeletonInfo) {
	if proto == nil {
		return
	}
	s.ID = proto.ID
	s.Name = proto.Name
	s.Description = proto.Description
	s.Type = proto.Type
	s.Source = proto.Source
	s.Enable = proto.Enable
	s.CreatedAt = proto.CreatedAt
	s.UpdatedAt = proto.UpdatedAt
}
