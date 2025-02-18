package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1602xxxx: ResourceModule

	ResourceModuleURIFormatIsInvalidErrCode         = 16020001
	ResourceModuleURIFormatIsInvalidErrMsg          = "uri format %s is invalid"
	ResourceModuleTypeMustBeDatasetOrImageErrCode   = 16020002
	ResourceModuleTypeMustBeDatasetOrImageErrMsg    = "type must be dataset or image"
	ResourceModuleProviderTypeIsNotSupportedErrCode = 16020003
	ResourceModuleProviderTypeIsNotSupportedErrMsg  = "provider type is not supported"
	ResourceModuleImageNameIsInvalidErrCode         = 1602004
	ResourceModuleImageNameIsInvalidErrMsg          = "image name is invalid"
	ResourceModuleResourceTypeIsNotSupportedErrCode = 16020005
	ResourceModuleResourceTypeIsNotSupportedErrMsg  = "resource type is not supported"
	ResourceModuleResourceNotFoundErrCode           = 16020006
	ResourceModuleResourceNotFoundErrMsg            = "resource not found"
)

var (
	// 1602xxxx: ResourceModule

	// 16020001(uri format %s is invalid)
	ResourceModuleURIFormatIsInvalidErr = tkErr.Error(ResourceModuleURIFormatIsInvalidErrCode, ResourceModuleURIFormatIsInvalidErrMsg)
	// 16020002(type must be dataset or image)
	ResourceModuleTypeMustBeDatasetOrImageErr = tkErr.Error(ResourceModuleTypeMustBeDatasetOrImageErrCode, ResourceModuleTypeMustBeDatasetOrImageErrMsg)
	// 16020003(provider type is not supported)
	ResourceModuleProviderTypeIsNotSupportedErr = tkErr.Error(ResourceModuleProviderTypeIsNotSupportedErrCode, ResourceModuleProviderTypeIsNotSupportedErrMsg)
	// 1602004(image name is invalid)
	ResourceModuleImageNameIsInvalidErr = tkErr.Error(ResourceModuleImageNameIsInvalidErrCode, ResourceModuleImageNameIsInvalidErrMsg)
	// 16020005(resource type is not supported)
	ResourceModuleResourceTypeIsNotSupportedErr = tkErr.Error(ResourceModuleResourceTypeIsNotSupportedErrCode, ResourceModuleResourceTypeIsNotSupportedErrMsg)
	// 16020006(resource not found)
	ResourceModuleResourceNotFoundErr = tkErr.Error(ResourceModuleResourceNotFoundErrCode, ResourceModuleResourceNotFoundErrMsg)
)
