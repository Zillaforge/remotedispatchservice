package constants

import tkErr "github.com/Zillaforge/toolkits/errors"

const (
	// 1601xxxx: DispatchModule

	DispatchModuleProvidersAreEmptyErrCode          = 16010001
	DispatchModuleProvidersAreEmptyErrMsg           = "providers are empty"
	DispatchModuleProvidersAreInvalidErrCode        = 16010002
	DispatchModuleProvidersAreInvalidErrMsg         = "providers are invalid"
	DispatchModuleProviderIsInvalidErrCode          = 16010003
	DispatchModuleProviderIsInvalidErrMsg           = "provider is invalid"
	DispatchModuleFieldIsRequiredErrCode            = 16010004
	DispatchModuleFieldIsRequiredErrMsg             = "%s is required"
	DispatchModuleFieldMustBeATypeErrCode           = 16010005
	DispatchModuleFieldMustBeATypeErrMsg            = "%s must be a %s"
	DispatchModuleProviderTypeIsNotSupportedErrCode = 16010006
	DispatchModuleProviderTypeIsNotSupportedErrMsg  = "provider type is not supported"
	DispatchModuleProviderNotFoundErrCode           = 16010007
	DispatchModuleProviderNotFoundErrMsg            = "%s provider not found"
	DispatchModuleProviderTypeIsIncorrectErrCode    = 16010008
	DispatchModuleProviderTypeIsIncorrectErrMsg     = "provider is not a/an %s type"
	DispatchModuleResourceNotFoundErrCode           = 16010009
	DispatchModuleResourceNotFoundErrMsg            = "%s resource not found"
	DispatchModuleResourceTypeIsIncorrectErrCode    = 16010010
	DispatchModuleResourceTypeIsIncorrectErrMsg     = "resource is not a/an %s type"
)

var (
	// 1601xxxx: DispatchModule

	// 16010001(providers are empty)
	DispatchModuleProvidersAreEmptyErr = tkErr.Error(DispatchModuleProvidersAreEmptyErrCode, DispatchModuleProvidersAreEmptyErrMsg)
	// 16010002(providers are invalid)
	DispatchModuleProvidersAreInvalidErr = tkErr.Error(DispatchModuleProvidersAreInvalidErrCode, DispatchModuleProvidersAreInvalidErrMsg)
	// 16010003(provider is invalid)
	DispatchModuleProviderIsInvalidErr = tkErr.Error(DispatchModuleProviderIsInvalidErrCode, DispatchModuleProviderIsInvalidErrMsg)
	// 16010004(%s is required)
	DispatchModuleFieldIsRequiredErr = tkErr.Error(DispatchModuleFieldIsRequiredErrCode, DispatchModuleFieldIsRequiredErrMsg)
	// 16010005(%s must be a %s)
	DispatchModuleFieldMustBeATypeErr = tkErr.Error(DispatchModuleFieldMustBeATypeErrCode, DispatchModuleFieldMustBeATypeErrMsg)
	// 16010006(provider type is not supported)
	DispatchModuleProviderTypeIsNotSupportedErr = tkErr.Error(DispatchModuleProviderTypeIsNotSupportedErrCode, DispatchModuleProviderTypeIsNotSupportedErrMsg)
	// 16010007(provider not found)
	DispatchModuleProviderNotFoundErr = tkErr.Error(DispatchModuleProviderNotFoundErrCode, DispatchModuleProviderNotFoundErrMsg)
	// 16010008(provider is not a/an %s type)
	DispatchModuleProviderTypeIsIncorrectErr = tkErr.Error(DispatchModuleProviderTypeIsIncorrectErrCode, DispatchModuleProviderTypeIsIncorrectErrMsg)
	// 16010009(resource not found)
	DispatchModuleResourceNotFoundErr = tkErr.Error(DispatchModuleResourceNotFoundErrCode, DispatchModuleResourceNotFoundErrMsg)
	// 16010010(resource is not a/an %s type)
	DispatchModuleResourceTypeIsIncorrectErr = tkErr.Error(DispatchModuleResourceTypeIsIncorrectErrCode, DispatchModuleResourceTypeIsIncorrectErrMsg)
)
