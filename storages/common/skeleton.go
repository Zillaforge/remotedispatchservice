package common

import (
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility/querydecoder"
)

type CountSkeletonInput struct {
	Where SkeletonWhere
	_     struct{}
}

type CountSkeletonOutput struct {
	Count int64
}

type SkeletonWhere struct {
	Enable *bool   `where:"enable"`
	Type   *string `where:"type"`
	querydecoder.Query
	_ struct{}
}

type CreateSkeletonInput struct {
	Skeleton tables.Skeleton
	_        struct{}
}

type CreateSkeletonOutput struct {
	Skeleton tables.Skeleton
}

type DeleteSkeletonInput struct {
	ID string
	_  struct{}
}

type DeleteSkeletonWhere struct {
	ID string
	_  struct{}
}

type GetSkeletonInput struct {
	ID string
	_  struct{}
}

type GetSkeletonOutput struct {
	Skeleton tables.Skeleton
}

type ListSkeletonsInput struct {
	Pagination *Pagination
	Where      SkeletonWhere
	_          struct{}
}

type ListSkeletonsOutput struct {
	Skeletons []tables.Skeleton
}

type UpdateSkeletonInput struct {
	ID         string
	UpdateData *SkeletonUpdateInfo
	_          struct{}
}

type SkeletonUpdateInfo struct {
	Description string
	Enable      *bool
	Source      string
	_           struct{}
}
