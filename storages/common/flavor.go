package common

import (
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility/querydecoder"
)

type CountFlavorInput struct {
	Where FlavorWhere
	_     struct{}
}

type CountFlavorOutput struct {
	Count int64
}

type CreateFlavorInput struct {
	Flavor tables.Flavor
	_      struct{}
}

type CreateFlavorOutput struct {
	Flavor tables.Flavor
}

type DeleteFlavorInput struct {
	ID string
	_  struct{}
}

type DeleteFlavorOutput struct {
}

type GetFlavorInput struct {
	ID string
	_  struct{}
}

type GetFlavorOutput struct {
	Flavor tables.Flavor
}

type ListFlavorsInput struct {
	Pagination *Pagination
	Where      FlavorWhere
	_          struct{}
}

// JobJoinTaskWhere ...
type FlavorWhere struct {
	Provider *string `where:"provider"`
	querydecoder.Query
	_ struct{}
}

type ListFlavorsOutput struct {
	Flavors []tables.Flavor
}

type FlavorUpdateInfo struct {
	MetaData *[]byte
	_        struct{}
}

type UpdateFlavorInput struct {
	ID         string
	UpdateData *FlavorUpdateInfo
	_          struct{}
}
