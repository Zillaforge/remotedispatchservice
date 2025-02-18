package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1600xxxx: Module

	ModuleInternalServerErrCode       = 16000000
	ModuleInternalServerErrMsg        = "internal server error"
	ModuleCollectTemplateErrCode      = 16000001
	ModuleCollectTemplateErrMsg       = "collect template err"
	ModuleExportTemplateFailedErrCode = 16000002
	ModuleExportTemplateFailedErrMsg  = "export template err"
)

var (
	// 1600xxxx: Module

	// 16000000(internal server error)
	ModuleInternalServerErr       = tkErr.Error(ModuleInternalServerErrCode, ModuleInternalServerErrMsg)
	ModuleCollectTemplateErr      = tkErr.Error(ModuleCollectTemplateErrCode, ModuleCollectTemplateErrMsg)
	ModuleExportTemplateFailedErr = tkErr.Error(ModuleExportTemplateFailedErrCode, ModuleExportTemplateFailedErrMsg)
)
