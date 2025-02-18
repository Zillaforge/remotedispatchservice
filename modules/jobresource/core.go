package jobresource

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

type jobResource struct {
	migrateMap map[MigrateMeta]*MigrateInfo
}

var _r *jobResource

func AddRule(meta MigrateMeta, info *MigrateInfo) {
	zap.L().Info(fmt.Sprintf("Add job resource rule: %s(name), %s(namespace)", meta.Name, meta.Namespace))
	if _r == nil {
		_r = &jobResource{
			migrateMap: make(map[MigrateMeta]*MigrateInfo),
		}
	}
	_r.migrateMap[meta] = info
}
