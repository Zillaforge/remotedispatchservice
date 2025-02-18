package common

import (
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

type Skeleton struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	_    struct{}
}

type SkeletonInterface interface {
	ExtractByProto(proto *pb.SkeletonInfo)
}

func (s *Skeleton) ExtractByProto(proto *pb.SkeletonInfo) {
	if proto == nil {
		return
	}
	s.ID = proto.ID
	s.Type = proto.Type
}
