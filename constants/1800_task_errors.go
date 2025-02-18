package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1800xxxx: Task

	TaskInternalServerErrCode      = 18000000
	TaskInternalServerErrMsg       = "internal server error"
	TaskResourceIsMigratingErrCode = 18000001
	TaskResourceIsMigratingErrMsg  = "resource is migrating, it could not be deleted"
)

var (
	// 1800xxxx: Task

	// 18000000(internal server error)
	TaskInternalServerErr = tkErr.Error(TaskInternalServerErrCode, TaskInternalServerErrMsg)
	// 18000001(resource is migrating, it could not be deleted)
	TaskResourceIsMigratingErr = tkErr.Error(TaskResourceIsMigratingErrCode, TaskResourceIsMigratingErrMsg)
)
