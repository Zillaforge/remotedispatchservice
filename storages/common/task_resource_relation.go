package common

import (
	"RemoteDispatchService/storages/tables"
)

type CreateTaskResourceMountRelationInput struct {
	TaskResourceMountRelation tables.TaskResourceMountRelation
	_                         struct{}
}

type CreateTaskResourceMountRelationOutput struct {
	TaskResourceMountRelation tables.TaskResourceMountRelation
}

type DeleteTaskResourceMountRelationInput struct {
	TaskID     string
	ResourceID string
	_          struct{}
}

type TaskResourceMountRelationUpdateInfo struct {
	TaskID     string
	ResourceID string
	MountPath  string
	_          struct{}
}
