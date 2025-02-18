package common

import (
	"encoding/json"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

type Flavor struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Metadata  map[string]interface{} `json:"metadata"`
	Provider  string                 `json:"provider"`
	CreatedAt string                 `json:"createdAt"`
	UpdatedAt string                 `json:"updatedAt"`
	_         struct{}
}

type FlavorInterface interface {
	ExtractByProto(proto *pb.FlavorInfo)
}

func (f *Flavor) ExtractByProto(proto *pb.FlavorInfo) {
	if proto == nil {
		return
	}
	f.ID = proto.ID
	f.Name = proto.Name

	metadata := map[string]interface{}{}
	json.Unmarshal(proto.MetaData, &metadata)
	f.Metadata = metadata

	f.Provider = proto.Provider
	f.CreatedAt = proto.CreatedAt
	f.UpdatedAt = proto.UpdatedAt
}
