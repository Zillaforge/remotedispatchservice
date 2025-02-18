package common

import (
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility/querydecoder"
	"time"
)

type CountResourceInput struct {
	Where ResourceWhere
	_     struct{}
}

type CountResourceOutput struct {
	Count int64
}

type CreateResourceInput struct {
	Resource tables.Resource
	_        struct{}
}

type CreateResourceOutput struct {
	Resource tables.Resource
}

type DeleteResourceInput struct {
	ResourceWhere
	_ struct{}
}

type DeleteResourceWhere struct {
	ID        string
	ProjectID string
	UserID    string
	_         struct{}
}

type GetResourceInput struct {
	ID string
	_  struct{}
}

type GetResourceOutput struct {
	Resource tables.Resource
}

type ListResourcesInput struct {
	Pagination *Pagination
	Where      ResourceWhere
	_          struct{}
}

type ListResourcesOutput struct {
	Resources []tables.Resource
}

type ResourceUpdateInfo struct {
	Description string
	Extra       *[]byte
	Status      string
	ExpiredAt   *time.Time
	LastSyncAt  time.Time
	_           struct{}
}

// ResourceWhere ...
type ResourceWhere struct {
	ProjectID *string `where:"project-id"`
	UserID    *string `where:"user-id"`
	Namespace *string `where:"namespace"`
	Provider  *string `where:"provider"`
	ID        *string `where:"id"`
	Type      *string `where:"type"`
	ExpiredAt *string `where:"expired-at"`
	querydecoder.Query
	_ struct{}
}

type UpdateResourceInput struct {
	ID         string
	UpdateData *ResourceUpdateInfo
	_          struct{}
}
