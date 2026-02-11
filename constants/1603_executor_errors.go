package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 16030000: executor
	ExecutorInternalServerErrCode                      = 16030000
	ExecutorInternalServerErrMsg                       = "internal server error"
	ExecutorUnsupportedSkeletonTypeErrCode             = 16030001
	ExecutorUnsupportedSkeletonTypeErrMsg              = "unsupported skeleton type"
	ExecutorJobNotFoundErrCode                         = 16030002
	ExecutorJobNotFoundErrMsg                          = "job not found"
	ExecutorInvalidGenericResourceSpecificationErrCode = 16030003
	ExecutorInvalidGenericResourceSpecificationErrMsg  = "invalid generic resource (gres) specification"
)

var (
	// 16030000: Executor
	ExecutorInternalServerErr          = tkErr.Error(ExecutorInternalServerErrCode, ExecutorInternalServerErrMsg)
	ExecutorUnsupportedSkeletonTypeErr = tkErr.Error(ExecutorUnsupportedSkeletonTypeErrCode, ExecutorUnsupportedSkeletonTypeErrMsg)
	ExecutorJobNotFoundErr             = tkErr.Error(ExecutorJobNotFoundErrCode, ExecutorJobNotFoundErrMsg)
	// 16030003(Invalid generic resource (gres) specification)
	ExecutorInvalidGenericResourceSpecificationErr = tkErr.Error(ExecutorInvalidGenericResourceSpecificationErrCode, ExecutorInvalidGenericResourceSpecificationErrMsg)
)
