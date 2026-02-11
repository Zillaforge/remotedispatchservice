package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1606xxxx: Job Resource Module

	JobResourceModuleTypeIsInvalidErrCode                        = 16060000
	JobResourceModuleTypeIsInvalidErrMsg                         = "type is invalid"
	JobResourceModuleNamespaceDoesNotSupportThisMigrationErrCode = 16060001
	JobResourceModuleNamespaceDoesNotSupportThisMigrationErrMsg  = "the namespace(%s) does not support this migration(%s)"
	JobResourceModuleTypeMustBeLogOrResultErrCode                = 16060002
	JobResourceModuleTypeMustBeLogOrResultErrMsg                 = "type must be log or result"
)

var (
	// 1606xxxx: Job Resource Module

	// 16060000(type is invalid)
	JobResourceModuleTypeIsInvalidErr = tkErr.Error(JobResourceModuleTypeIsInvalidErrCode, JobResourceModuleTypeIsInvalidErrMsg)
	// 16060001(the namespace(%s) does not support this migration(%s))
	JobResourceModuleNamespaceDoesNotSupportThisMigrationErr = tkErr.Error(JobResourceModuleNamespaceDoesNotSupportThisMigrationErrCode, JobResourceModuleNamespaceDoesNotSupportThisMigrationErrMsg)
	// 16060002(type must be log or result)
	JobResourceModuleTypeMustBeLogOrResultErr = tkErr.Error(JobResourceModuleTypeMustBeLogOrResultErrCode, JobResourceModuleTypeMustBeLogOrResultErrMsg)
)
