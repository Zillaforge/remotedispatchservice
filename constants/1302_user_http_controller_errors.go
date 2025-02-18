package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1302xxxx: User HTTP Controller

	UserAPIResourceNotFoundErrCode                        = 13020000
	UserAPIResourceNotFoundErrMsg                         = "resource not found"
	UserAPIResourceSchemeInvalidErrCode                   = 13020001
	UserAPIResourceSchemeInvalidErrMsg                    = "resource scheme invalid"
	UserAPIResourceProviderInvalidErrCode                 = 13020002
	UserAPIResourceProviderInvalidErrMsg                  = "resource provider invalid"
	UserAPIResourceNamespaceInvalidErrCode                = 13020003
	UserAPIResourceNamespaceInvalidErrMsg                 = "resource namespace is invalid"
	UserAPIResourceTypeInvalidErrCode                     = 13020004
	UserAPIResourceTypeInvalidErrMsg                      = "resource type is invalid"
	UserAPIResourceStateCannotBeSyncErrCode               = 13020005
	UserAPIResourceStateCannotBeSyncErrMsg                = "resource current state can't be sync"
	UserAPIResourceAlreadyInUseErrCode                    = 13020006
	UserAPIResourceAlreadyInUseErrMsg                     = "resource already in use"
	UserAPIFlavorNotFoundErrCode                          = 13020007
	UserAPIFlavorNotFoundErrMsg                           = "flavor not found"
	UserAPIFlavorAlreadyInUseErrCode                      = 13020008
	UserAPIFlavorAlreadyInUseErrMsg                       = "flavor already in use"
	UserAPIResourceIsMigratingErrCode                     = 13020009
	UserAPIResourceIsMigratingErrMsg                      = "resource is migrating, it could not be deleted"
	UserAPITaskNamespaceInvalidErrCode                    = 13020010
	UserAPITaskNamespaceInvalidErrMsg                     = "task namespace is invalid"
	UserAPITaskProviderInvalidErrCode                     = 13020011
	UserAPITaskProviderInvalidErrMsg                      = "task provider is invalid"
	UserAPITaskNotFoundErrCode                            = 13020012
	UserAPITaskNotFoundErrMsg                             = "task not found"
	UserAPIJobNotFoundErrCode                             = 13020013
	UserAPIJobNotFoundErrMsg                              = "job not found"
	UserAPINamespaceIsNotTheSameAsErrCode                 = 13020014
	UserAPINamespaceIsNotTheSameAsErrMsg                  = "namespace of %s is not the same as %s"
	UserAPIProviderIsNotTheSameAsErrCode                  = 13020015
	UserAPIProviderIsNotTheSameAsErrMsg                   = "provider of %s is not the same as %s"
	UserAPIJobSchemeInvalidErrCode                        = 13020016
	UserAPIJobSchemeInvalidErrMsg                         = "job scheme invalid"
	UserAPIResourceIsNotReadyErrCode                      = 13020017
	UserAPIResourceIsNotReadyErrMsg                       = "resource is not ready"
	UserAPISkeletonNotFoundErrCode                        = 13020018
	UserAPISkeletonNotFoundErrMsg                         = "skeleton not found"
	UserAPITaskOutputMountPathsNeedAbsolutePathErrCode    = 13020019
	UserAPITaskOutputMountPathsNeedAbsolutePathErrMsg     = "task output mount paths need absolute path"
	UserAPIJobIDIsRequiredErrCode                         = 13020020
	UserAPIJobIDIsRequiredErrMsg                          = "job id is required"
	UserAPILogFileNotFoundErrCode                         = 13020021
	UserAPILogFileNotFoundErrMsg                          = "log file not found"
	UserAPIJobStateCannotBeTerminateErrCode               = 13020022
	UserAPIJobStateCannotBeTerminateErrMsg                = "job current state can not be terminate"
	UserAPIResourceIsQueueingErrCode                      = 13020023
	UserAPIResourceIsQueueingErrMsg                       = "resource is queueing, it could not be deleted"
	UserAPIProjectNotFoundErrCode                         = 13020024
	UserAPIProjectNotFoundErrMsg                          = "project not found"
	UserAPIJobCannotBeDeletedErrCode                      = 13020025
	UserAPIJobCannotBeDeletedErrMsg                       = "job cannot be deleted"
	UserAPIJobYouMustDeleteAllOfJobsFirstErrCode          = 13020026
	UserAPIJobYouMustDeleteAllOfJobsFirstErrMsg           = "you must delete all of jobs first"
	UserAPITaskMissingImageTypeResourceErrCode            = 13020027
	UserAPITaskMissingImageTypeResourceErrMsg             = "the task must contain at least one image type resource"
	UserAPICreatorIsNotTheSameAsErrCode                   = 13020028
	UserAPICreatorIsNotTheSameAsErrMsg                    = "creator of %s is not the same as %s"
	UserAPIYouMustWaitAllOfJobsCalculationCompleteErrCode = 13020029
	UserAPIYouMustWaitAllOfJobsCalculationCompleteErrMsg  = "you must wait all of jobs calculation complete"
	UserAPIDuplicateResourceDetectedErrCode               = 13020030
	UserAPIDuplicateResourceDetectedErrMsg                = "duplicate resource %s detected"
	UserAPIDirectoryIsAlreadyMountedErrCode               = 13020031
	UserAPIDirectoryIsAlreadyMountedErrMsg                = "directory %s is already mounted"
	UserAPIJobInvalidGenericResourceSpecificationErrCode  = 13020032
	UserAPIJobInvalidGenericResourceSpecificationErrMsg   = "invalid generic resource (gres) specification"
)

var (
	// 1302xxxx: User HTTP Controller

	// 13020000(resource not found)
	UserAPIResourceNotFoundErr = tkErr.Error(UserAPIResourceNotFoundErrCode, UserAPIResourceNotFoundErrMsg)
	// 13020001(resource scheme invalid)
	UserAPIResourceSchemeInvalidErr = tkErr.Error(UserAPIResourceSchemeInvalidErrCode, UserAPIResourceSchemeInvalidErrMsg)
	// 13020002(resource provider invalid)
	UserAPIResourceProviderInvalidErr = tkErr.Error(UserAPIResourceProviderInvalidErrCode, UserAPIResourceProviderInvalidErrMsg)
	// 13020003(resource namespace is invalid)
	UserAPIResourceNamespaceInvalidErr = tkErr.Error(UserAPIResourceNamespaceInvalidErrCode, UserAPIResourceNamespaceInvalidErrMsg)
	// 13020004(resource type is invalid)
	UserAPIResourceTypeInvalidErr = tkErr.Error(UserAPIResourceTypeInvalidErrCode, UserAPIResourceTypeInvalidErrMsg)
	// 13020005(resource current state can't be sync)
	UserAPIResourceStateCannotBeSyncErr = tkErr.Error(UserAPIResourceStateCannotBeSyncErrCode, UserAPIResourceStateCannotBeSyncErrMsg)
	// 13020006(resource already in use)
	UserAPIResourceAlreadyInUseErr = tkErr.Error(UserAPIResourceAlreadyInUseErrCode, UserAPIResourceAlreadyInUseErrMsg)
	// 13020007(flavor not found)
	UserAPIFlavorNotFoundErr = tkErr.Error(UserAPIFlavorNotFoundErrCode, UserAPIFlavorNotFoundErrMsg)
	// 13020008(flavor already in use)
	UserAPIFlavorAlreadyInUseErr = tkErr.Error(UserAPIFlavorAlreadyInUseErrCode, UserAPIFlavorAlreadyInUseErrMsg)
	// 13020009(resource is migrating, it could not be deleted)
	UserAPIResourceIsMigratingErr = tkErr.Error(UserAPIResourceIsMigratingErrCode, UserAPIResourceIsMigratingErrMsg)
	// 13020010(task namespace is invalid)
	UserAPITaskNamespaceInvalidErr = tkErr.Error(UserAPITaskNamespaceInvalidErrCode, UserAPITaskNamespaceInvalidErrMsg)
	// 13020011(task provider is invalid)
	UserAPITaskProviderInvalidErr = tkErr.Error(UserAPITaskProviderInvalidErrCode, UserAPITaskProviderInvalidErrMsg)
	// 13020012(task not found)
	UserAPITaskNotFoundErr = tkErr.Error(UserAPITaskNotFoundErrCode, UserAPITaskNotFoundErrMsg)
	// 13020013(job not found)
	UserAPIJobNotFoundErr = tkErr.Error(UserAPIJobNotFoundErrCode, UserAPIJobNotFoundErrMsg)
	// 13020014(namespace of %s is not the same as %s)
	UserAPINamespaceIsNotTheSameAsErr = tkErr.Error(UserAPINamespaceIsNotTheSameAsErrCode, UserAPINamespaceIsNotTheSameAsErrMsg)
	// 13020015(provider of %s is not the same as %s)
	UserAPIProviderIsNotTheSameAsErr = tkErr.Error(UserAPIProviderIsNotTheSameAsErrCode, UserAPIProviderIsNotTheSameAsErrMsg)
	// 13020016(job scheme invalid)
	UserAPIJobSchemeInvalidErr = tkErr.Error(UserAPIJobSchemeInvalidErrCode, UserAPIJobSchemeInvalidErrMsg)
	// 13020017(resource is not ready)
	UserAPIResourceIsNotReadyErr = tkErr.Error(UserAPIResourceIsNotReadyErrCode, UserAPIResourceIsNotReadyErrMsg)
	// 13020018(skeleton not found)
	UserAPISkeletonNotFoundErr = tkErr.Error(UserAPISkeletonNotFoundErrCode, UserAPISkeletonNotFoundErrMsg)
	// 13020019(task output mount paths need absolute path)
	UserAPITaskOutputMountPathsNeedAbsolutePathErr = tkErr.Error(UserAPITaskOutputMountPathsNeedAbsolutePathErrCode, UserAPITaskOutputMountPathsNeedAbsolutePathErrMsg)
	// 13020020(job id is required)
	UserAPIJobIDIsRequiredErr = tkErr.Error(UserAPIJobIDIsRequiredErrCode, UserAPIJobIDIsRequiredErrMsg)
	// 13020021(log file not found)
	UserAPILogFileNotFoundErr = tkErr.Error(UserAPILogFileNotFoundErrCode, UserAPILogFileNotFoundErrMsg)
	// 13020022(job current state can not be terminate)
	UserAPIJobStateCannotBeTerminateErr = tkErr.Error(UserAPIJobStateCannotBeTerminateErrCode, UserAPIJobStateCannotBeTerminateErrMsg)
	// 13020023(resource is queueing, it could not be deleted)
	UserAPIResourceIsQueueingErr = tkErr.Error(UserAPIResourceIsQueueingErrCode, UserAPIResourceIsQueueingErrMsg)
	// 13020024(project not found)
	UserAPIProjectNotFoundErr = tkErr.Error(UserAPIProjectNotFoundErrCode, UserAPIProjectNotFoundErrMsg)
	// 13020025(job cannot be deleted)
	UserAPIJobCannotBeDeletedErr = tkErr.Error(UserAPIJobCannotBeDeletedErrCode, UserAPIJobCannotBeDeletedErrMsg)
	// 13020026(you must delete all of jobs first)
	UserAPIJobYouMustDeleteAllOfJobsFirstErr = tkErr.Error(UserAPIJobYouMustDeleteAllOfJobsFirstErrCode, UserAPIJobYouMustDeleteAllOfJobsFirstErrMsg)
	// 13020027(task missing image type resource)
	UserAPITaskMissingImageTypeResourceErr = tkErr.Error(UserAPITaskMissingImageTypeResourceErrCode, UserAPITaskMissingImageTypeResourceErrMsg)
	// 13020028(creator of %s is not the same as %s)
	UserAPICreatorIsNotTheSameAsErr = tkErr.Error(UserAPICreatorIsNotTheSameAsErrCode, UserAPICreatorIsNotTheSameAsErrMsg)
	// 13020029(you must wait all of jobs calculation complete)
	UserAPIYouMustWaitAllOfJobsCalculationCompleteErr = tkErr.Error(UserAPIYouMustWaitAllOfJobsCalculationCompleteErrCode, UserAPIYouMustWaitAllOfJobsCalculationCompleteErrMsg)
	// 13020030(duplicate resource %s detected)
	UserAPIDuplicateResourceDetectedErr = tkErr.Error(UserAPIDuplicateResourceDetectedErrCode, UserAPIDuplicateResourceDetectedErrMsg)
	// 13020031(directory %s is already mounted)
	UserAPIDirectoryIsAlreadyMountedErr = tkErr.Error(UserAPIDirectoryIsAlreadyMountedErrCode, UserAPIDirectoryIsAlreadyMountedErrMsg)
	// 13020032(invalid generic resource (gres) specification)
	UserAPIJobInvalidGenericResourceSpecificationErr = tkErr.Error(UserAPIJobInvalidGenericResourceSpecificationErrCode, UserAPIJobInvalidGenericResourceSpecificationErrMsg)
)
