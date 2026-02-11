package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1500xxxx: Storage

	StorageInternalServerErrCode                          = 15000000
	StorageInternalServerErrMsg                           = "internal server error"
	StorageResourceInUseErrCode                           = 15000001
	StorageResourceInUseErrMsg                            = "resource in use by task"
	StorageResourceNotFoundErrCode                        = 15000002
	StorageResourceNotFoundErrMsg                         = "resource not found"
	StorageFlavorInUseErrCode                             = 15000003
	StorageFlavorInUseErrMsg                              = "flavor in use by task"
	StorageFlavorNotFoundErrCode                          = 15000004
	StorageFlavorNotFoundErrMsg                           = "flavor not found"
	StorageSkeletonInUseErrCode                           = 15000005
	StorageSkeletonInUseErrMsg                            = "skeleton in use by task"
	StorageSkeletonNotFoundErrCode                        = 15000006
	StorageSkeletonNotFoundErrMsg                         = "skeleton not found"
	StorageJobNotFoundErrCode                             = 15000007
	StorageJobNotFoundErrMsg                              = "job not found"
	StorageTaskNotFoundErrCode                            = 15000008
	StorageTaskNotFoundErrMsg                             = "task not found"
	StorageJobResourceNotFoundErrCode                     = 15000009
	StorageJobResourceNotFoundErrMsg                      = "job resource not found"
	StorageJobResourceIsAlreadyExistErrCode               = 15000010
	StorageJobResourceIsAlreadyExistErrMsg                = "job resource is already exist"
	StorageTaskResourceMountRelationIsAlreadyExistErrCode = 15000011
	StorageTaskResourceMountRelationIsAlreadyExistErrMsg  = "task resource mount relation is already exist"
)

var (
	// 1500xxxx: Storage

	// 15000000(internal server error)
	StorageInternalServerErr = tkErr.Error(StorageInternalServerErrCode, StorageInternalServerErrMsg)
	// 15000001(resource in use by task)
	StorageResourceInUseErr = tkErr.Error(StorageResourceInUseErrCode, StorageResourceInUseErrMsg)
	// 15000002(resource not found)
	StorageResourceNotFoundErr = tkErr.Error(StorageResourceNotFoundErrCode, StorageResourceNotFoundErrMsg)
	// 15000003(flavor in use by task)
	StorageFlavorInUseErr = tkErr.Error(StorageFlavorInUseErrCode, StorageFlavorInUseErrMsg)
	// 15000004(flavor not found)
	StorageFlavorNotFoundErr = tkErr.Error(StorageFlavorNotFoundErrCode, StorageFlavorNotFoundErrMsg)
	// 15000005(skeleton in use by task)
	StorageSkeletonInUseErr = tkErr.Error(StorageSkeletonInUseErrCode, StorageSkeletonInUseErrMsg)
	// 15000006(skeleton not found)
	StorageSkeletonNotFoundErr = tkErr.Error(StorageSkeletonNotFoundErrCode, StorageSkeletonNotFoundErrMsg)
	// 15000007(job not found)
	StorageJobNotFoundErr = tkErr.Error(StorageJobNotFoundErrCode, StorageJobNotFoundErrMsg)
	// 15000008(task not found)
	StorageTaskNotFoundErr = tkErr.Error(StorageTaskNotFoundErrCode, StorageTaskNotFoundErrMsg)
	// 15000009(job resource not found)
	StorageJobResourceNotFoundErr = tkErr.Error(StorageJobResourceNotFoundErrCode, StorageJobResourceNotFoundErrMsg)
	// 15000010(job resource is already exist)
	StorageJobResourceIsAlreadyExistErr = tkErr.Error(StorageJobResourceIsAlreadyExistErrCode, StorageJobResourceIsAlreadyExistErrMsg)
	// 15000011(task resource relation is already exist)
	StorageTaskResourceMountRelationIsAlreadyExistErr = tkErr.Error(StorageTaskResourceMountRelationIsAlreadyExistErrCode, StorageTaskResourceMountRelationIsAlreadyExistErrMsg)
)
