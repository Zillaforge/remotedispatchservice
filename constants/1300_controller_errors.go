package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1300xxxx: Controller

	ControllerInternalServerErrCode    = 13000000
	ControllerInternalServerErrMsg     = "internal server error"
	ControllerWhereQueryInvalidErrCode = 13000001
	ControllerWhereQueryInvalidErrMsg  = "where query invalid"
	ControllerScopeNotFoundErrCode     = 13000002
	ControllerScopeNotFoundErrMsg      = "scope %s key not found"
)

var (
	// 1300xxxx: Controller

	// 13000000(internal server error)
	ControllerInternalServerErr = tkErr.Error(ControllerInternalServerErrCode, ControllerInternalServerErrMsg)
	// 13000001(where query invalid)
	ControllerWhereQueryInvalidErr = tkErr.Error(ControllerWhereQueryInvalidErrCode, ControllerWhereQueryInvalidErrMsg)
	// 13000002(scope %s key not found)
	ControllerScopeNotFoundErr = tkErr.Error(ControllerScopeNotFoundErrCode, ControllerScopeNotFoundErrMsg)
)
