package resource

import (
	"fmt"

	"go.uber.org/zap"
)

type MigrateMeta struct {
	Name      string
	Namespace string
	_         struct{}
}

type MigrateInfo struct {
	Source      interface{}
	Destination interface{}
	_           struct{}
}

type resource struct {
	migrateMap map[MigrateMeta]*MigrateInfo
}

var _r *resource

type InitInput struct {
	_ struct{}
}

func AddRule(meta MigrateMeta, info *MigrateInfo) {
	zap.L().Info(fmt.Sprintf("Add resource rule: %s(name), %s(namespace)", meta.Name, meta.Namespace))
	if _r == nil {
		_r = &resource{
			migrateMap: make(map[MigrateMeta]*MigrateInfo),
		}
	}
	_r.migrateMap[meta] = info
}

type Extra struct {
	Capacity *Capacity `json:"capacity,omitempty"`
	_        struct{}
}

type Capacity struct {
	Bytes    int `json:"bytes"`
	Count    int `json:"count"`
	Sizeless int `json:"sizeless"`
	_        struct{}
}
