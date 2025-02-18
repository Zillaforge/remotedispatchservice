package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1301xxxx: Admin HTTP Controller

	AdminControllerLogFileNotFoundErrCode                  = 13010000
	AdminControllerLogFileNotFoundErrMsg                   = "log file not found"
	AdminControllerSenderMalformedInputErrCode             = 13010001
	AdminControllerSenderMalformedInputErrMsg              = "input format is invalid (%s)"
	AdminAPIFlavorNotFoundErrCode                          = 13010002
	AdminAPIFlavorNotFoundErrMsg                           = "flavor not found"
	AdminAPIFlavorAlreadyInUseErrCode                      = 13010003
	AdminAPIFlavorAlreadyInUseErrMsg                       = "flavor already in use"
	AdminAPISkeletonTypeInvalidErrCode                     = 13010004
	AdminAPISkeletonTypeInvalidErrMsg                      = "skeleton type is invalid"
	AdminAPISkeletonNotFoundErrCode                        = 13010005
	AdminAPISkeletonNotFoundErrMsg                         = "skeleton not found"
	AdminAPISkeletonAlreadyInUseErrCode                    = 13010006
	AdminAPISkeletonAlreadyInUseErrMsg                     = "skeleton already in use"
	AdminAPIResourceNotFoundErrCode                        = 13010007
	AdminAPIResourceNotFoundErrMsg                         = "resource not found"
	AdminAPINamespaceIsRequiredErrCode                     = 13010008
	AdminAPINamespaceIsRequiredErrMsg                      = "namespace is required"
	AdminAPINamespaceIsNotAllowedErrCode                   = 13010009
	AdminAPINamespaceIsNotAllowedErrMsg                    = "namespace is not allowed"
	AdminAPIResourceNamespaceInvalidErrCode                = 13010010
	AdminAPIResourceNamespaceInvalidErrMsg                 = "resource namespace is invalid"
	AdminAPIResourceTypeInvalidErrCode                     = 13010011
	AdminAPIResourceTypeInvalidErrMsg                      = "resource type is invalid"
	AdminAPIResourceSchemeInvalidErrCode                   = 13010012
	AdminAPIResourceSchemeInvalidErrMsg                    = "resource scheme invalid"
	AdminAPIResourceProviderInvalidErrCode                 = 13010013
	AdminAPIResourceProviderInvalidErrMsg                  = "resource provider invalid"
	AdminAPIResourceIsNotReadyErrCode                      = 13010014
	AdminAPIResourceIsNotReadyErrMsg                       = "resource is not ready"
	AdminAPITaskNamespaceInvalidErrCode                    = 13010015
	AdminAPITaskNamespaceInvalidErrMsg                     = "task namespace is invalid"
	AdminAPITaskProviderInvalidErrCode                     = 13010016
	AdminAPITaskProviderInvalidErrMsg                      = "task provider is invalid"
	AdminAPINamespaceIsNotTheSameAsErrCode                 = 13010017
	AdminAPINamespaceIsNotTheSameAsErrMsg                  = "namespace of %s is not the same as %s"
	AdminAPIProviderIsNotTheSameAsErrCode                  = 13010018
	AdminAPIProviderIsNotTheSameAsErrMsg                   = "provider of %s is not the same as %s"
	AdminAPITaskOutputMountPathsNeedAbsolutePathErrCode    = 13010019
	AdminAPITaskOutputMountPathsNeedAbsolutePathErrMsg     = "task output mount paths need absolute path"
	AdminAPITaskNotFoundErrCode                            = 13010020
	AdminAPITaskNotFoundErrMsg                             = "task not found"
	AdminAPIJobSchemeInvalidErrCode                        = 13010021
	AdminAPIJobSchemeInvalidErrMsg                         = "job scheme invalid"
	AdminAPIJobNotFoundErrCode                             = 13010022
	AdminAPIJobNotFoundErrMsg                              = "job not found"
	AdminAPILogFileNotFoundErrCode                         = 13010023
	AdminAPILogFileNotFoundErrMsg                          = "log file not found"
	AdminAPIJobIDIsRequiredErrCode                         = 13010024
	AdminAPIJobIDIsRequiredErrMsg                          = "job id is required"
	AdminAPIProjectNotFoundErrCode                         = 13010025
	AdminAPIProjectNotFoundErrMsg                          = "project not found"
	AdminAPIResourceStateCannotBeSyncErrCode               = 13010026
	AdminAPIResourceStateCannotBeSyncErrMsg                = "resource current state can't be sync"
	AdminAPIJobStateCannotBeTerminateErrCode               = 13010027
	AdminAPIJobStateCannotBeTerminateErrMsg                = "job current state can not be terminate"
	AdminAPIJobCannotBeDeletedErrCode                      = 13010028
	AdminAPIJobCannotBeDeletedErrMsg                       = "job cannot be deleted"
	AdminAPIJobYouMustDeleteAllOfJobsFirstErrCode          = 13010029
	AdminAPIJobYouMustDeleteAllOfJobsFirstErrMsg           = "you must delete all of jobs first"
	AdminAPITaskMissingImageTypeResourceErrCode            = 13010030
	AdminAPITaskMissingImageTypeResourceErrMsg             = "the task must contain at least one image type resource"
	AdminAPICreatorIsNotTheSameAsErrCode                   = 13010031
	AdminAPICreatorIsNotTheSameAsErrMsg                    = "creator of %s is not the same as %s"
	AdminAPIFlavorProviderInvalidErrCode                   = 13010032
	AdminAPIFlavorProviderInvalidErrMsg                    = "flavor provider is invalid"
	AdminAPIYouMustWaitAllOfJobsCalculationCompleteErrCode = 13010033
	AdminAPIYouMustWaitAllOfJobsCalculationCompleteErrMsg  = "you must wait all of jobs calculation complete"
	AdminAPIYouMustDeleteJobFirstErrCode                   = 13010034
	AdminAPIYouMustDeleteJobFirstErrMsg                    = "you must soft-delete the %s job first"
	AdminAPIPricingInProgressErrCode                       = 13010035
	AdminAPIPricingInProgressErrMsg                        = "pricing in progress"
	AdminAPIJobResourceIsMigratingErrCode                  = 13010036
	AdminAPIJobResourceIsMigratingErrMsg                   = "%s job resource is migrating"
)

var (
	// 1301xxxx: Admin HTTP Controller

	// 13010000(log file not found)
	AdminControllerLogFileNotFoundErr = tkErr.Error(AdminControllerLogFileNotFoundErrCode, AdminControllerLogFileNotFoundErrMsg)
	// 13010001(input format is invalid (%s))
	AdminControllerSenderMalformedInputErr = tkErr.Error(AdminControllerSenderMalformedInputErrCode, AdminControllerSenderMalformedInputErrMsg)
	// 13010002(flavor not found)
	AdminAPIFlavorNotFoundErr = tkErr.Error(AdminAPIFlavorNotFoundErrCode, AdminAPIFlavorNotFoundErrMsg)
	// 13010003(flavor already in use)
	AdminAPIFlavorAlreadyInUseErr = tkErr.Error(AdminAPIFlavorAlreadyInUseErrCode, AdminAPIFlavorAlreadyInUseErrMsg)
	// 13010004(skeleton type is invalid)
	AdminAPISkeletonTypeInvalidErr = tkErr.Error(AdminAPISkeletonTypeInvalidErrCode, AdminAPISkeletonTypeInvalidErrMsg)
	// 13010005(skeleton not found)
	AdminAPISkeletonNotFoundErr = tkErr.Error(AdminAPISkeletonNotFoundErrCode, AdminAPISkeletonNotFoundErrMsg)
	// 13010006(skeleton already in use)
	AdminAPISkeletonAlreadyInUseErr = tkErr.Error(AdminAPISkeletonAlreadyInUseErrCode, AdminAPISkeletonAlreadyInUseErrMsg)
	// 13010007(resource not found)
	AdminAPIResourceNotFoundErr = tkErr.Error(AdminAPIResourceNotFoundErrCode, AdminAPIResourceNotFoundErrMsg)
	// 13010008(namespace is required)
	AdminAPINamespaceIsRequiredErr = tkErr.Error(AdminAPINamespaceIsRequiredErrCode, AdminAPINamespaceIsRequiredErrMsg)
	// 13010009(namespace is not allowed)
	AdminAPINamespaceIsNotAllowedErr = tkErr.Error(AdminAPINamespaceIsNotAllowedErrCode, AdminAPINamespaceIsNotAllowedErrMsg)
	// 13010010(resource namespace is invalid)
	AdminAPIResourceNamespaceInvalidErr = tkErr.Error(AdminAPIResourceNamespaceInvalidErrCode, AdminAPIResourceNamespaceInvalidErrMsg)
	// 13010011(resource type is invalid)
	AdminAPIResourceTypeInvalidErr = tkErr.Error(AdminAPIResourceTypeInvalidErrCode, AdminAPIResourceTypeInvalidErrMsg)
	// 13010012(resource scheme invalid)
	AdminAPIResourceSchemeInvalidErr = tkErr.Error(AdminAPIResourceSchemeInvalidErrCode, AdminAPIResourceSchemeInvalidErrMsg)
	// 13010013(resource provider invalid)
	AdminAPIResourceProviderInvalidErr = tkErr.Error(AdminAPIResourceProviderInvalidErrCode, AdminAPIResourceProviderInvalidErrMsg)
	// 13010014(resource is not ready)
	AdminAPIResourceIsNotReadyErr = tkErr.Error(AdminAPIResourceIsNotReadyErrCode, AdminAPIResourceIsNotReadyErrMsg)
	// 13010015(task namespace is invalid)
	AdminAPITaskNamespaceInvalidErr = tkErr.Error(AdminAPITaskNamespaceInvalidErrCode, AdminAPITaskNamespaceInvalidErrMsg)
	// 13010016(task provider is invalid)
	AdminAPITaskProviderInvalidErr = tkErr.Error(AdminAPITaskProviderInvalidErrCode, AdminAPITaskProviderInvalidErrMsg)
	// 13010017(namespace of %s is not the same as %s)
	AdminAPINamespaceIsNotTheSameAsErr = tkErr.Error(AdminAPINamespaceIsNotTheSameAsErrCode, AdminAPINamespaceIsNotTheSameAsErrMsg)
	// 13010018(provider of %s is not the same as %s)
	AdminAPIProviderIsNotTheSameAsErr = tkErr.Error(AdminAPIProviderIsNotTheSameAsErrCode, AdminAPIProviderIsNotTheSameAsErrMsg)
	// 13010019(task output mount paths need absolute path)
	AdminAPITaskOutputMountPathsNeedAbsolutePathErr = tkErr.Error(AdminAPITaskOutputMountPathsNeedAbsolutePathErrCode, AdminAPITaskOutputMountPathsNeedAbsolutePathErrMsg)
	// 13010020(task not found)
	AdminAPITaskNotFoundErr = tkErr.Error(AdminAPITaskNotFoundErrCode, AdminAPITaskNotFoundErrMsg)
	// 13010021(job scheme invalid)
	AdminAPIJobSchemeInvalidErr = tkErr.Error(AdminAPIJobSchemeInvalidErrCode, AdminAPIJobSchemeInvalidErrMsg)
	// 13010022(job not found)
	AdminAPIJobNotFoundErr = tkErr.Error(AdminAPIJobNotFoundErrCode, AdminAPIJobNotFoundErrMsg)
	// 13010023(log file not found)
	AdminAPILogFileNotFoundErr = tkErr.Error(AdminAPILogFileNotFoundErrCode, AdminAPILogFileNotFoundErrMsg)
	// 13010024(job id is required)
	AdminAPIJobIDIsRequiredErr = tkErr.Error(AdminAPIJobIDIsRequiredErrCode, AdminAPIJobIDIsRequiredErrMsg)
	// 13010025(project not found)
	AdminAPIProjectNotFoundErr = tkErr.Error(AdminAPIProjectNotFoundErrCode, AdminAPIProjectNotFoundErrMsg)
	// 13010026(job current state can't be sync)
	AdminAPIResourceStateCannotBeSyncErr = tkErr.Error(AdminAPIResourceStateCannotBeSyncErrCode, AdminAPIResourceStateCannotBeSyncErrMsg)
	// 13010027(job current state can not be terminate)
	AdminAPIJobStateCannotBeTerminateErr = tkErr.Error(AdminAPIJobStateCannotBeTerminateErrCode, AdminAPIJobStateCannotBeTerminateErrMsg)
	// 13010028(job cannot be deleted)
	AdminAPIJobCannotBeDeletedErr = tkErr.Error(AdminAPIJobCannotBeDeletedErrCode, AdminAPIJobCannotBeDeletedErrMsg)
	// 13010029(you must delete all of jobs first)
	AdminAPIJobYouMustDeleteAllOfJobsFirstErr = tkErr.Error(AdminAPIJobYouMustDeleteAllOfJobsFirstErrCode, AdminAPIJobYouMustDeleteAllOfJobsFirstErrMsg)
	// 13010030(task missing image type resource)
	AdminAPITaskMissingImageTypeResourceErr = tkErr.Error(AdminAPITaskMissingImageTypeResourceErrCode, AdminAPITaskMissingImageTypeResourceErrMsg)
	// 13010031(creator of %s is not the same as %s)
	AdminAPICreatorIsNotTheSameAsErr = tkErr.Error(AdminAPICreatorIsNotTheSameAsErrCode, AdminAPICreatorIsNotTheSameAsErrMsg)
	// 13010032(flavor provider is invalid)
	AdminAPIFlavorProviderInvalidErr = tkErr.Error(AdminAPIFlavorProviderInvalidErrCode, AdminAPIFlavorProviderInvalidErrMsg)
	// 13010033(you must wait all of jobs calculation complete)
	AdminAPIYouMustWaitAllOfJobsCalculationCompleteErr = tkErr.Error(AdminAPIYouMustWaitAllOfJobsCalculationCompleteErrCode, AdminAPIYouMustWaitAllOfJobsCalculationCompleteErrMsg)
	// 13010034(you must soft-delete the %s job first)
	AdminAPIYouMustDeleteJobFirstErr = tkErr.Error(AdminAPIYouMustDeleteJobFirstErrCode, AdminAPIYouMustDeleteJobFirstErrMsg)
	// 13010035(pricing in progress)
	AdminAPIPricingInProgressErr = tkErr.Error(AdminAPIPricingInProgressErrCode, AdminAPIPricingInProgressErrMsg)
	// 13010036(%s job resource is migrating)
	AdminAPIJobResourceIsMigratingErr = tkErr.Error(AdminAPIJobResourceIsMigratingErrCode, AdminAPIJobResourceIsMigratingErrMsg)
)
