package common

import (
	cnt "RemoteDispatchService/constants"
	"fmt"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

type TaskResourceDetail struct {
	ResourceID string `json:"resourceId"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Path       string `json:"path"`
	_          struct{}
}

type TaskResourceDetailInterface interface {
	ExtractByProto(proto *pb.TaskResourceDetailInfo)
}

func (t *TaskResourceDetail) ExtractByProto(proto *pb.TaskResourceDetailInfo) {
	if proto == nil {
		return
	}
	t.ResourceID = proto.TaskResourceMountRelationInfo.ResourceID
	t.Type = proto.ResourceInfo.Type
	t.Name = proto.ResourceInfo.Name
	switch proto.ResourceInfo.Type {
	// Resource Type 為 dataset 時，則回傳 MountPath
	case cnt.ResourceTypeDataset:
		if proto.TaskResourceMountRelationInfo.MountPath != nil {
			t.Path = fmt.Sprintf("%s:%s", proto.ResourceInfo.URI, *proto.TaskResourceMountRelationInfo.MountPath)
		}
	// Resource Type 為 image 時，回傳 URI 字串中的 Image 名稱
	case cnt.ResourceTypeImage:
		t.Path = proto.ResourceInfo.URI
	}
}
