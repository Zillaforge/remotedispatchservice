package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1604xxxx: Rclone Module

	RcloneModuleResponseStatusCodeIsNotOKErrCode = 16040000
	RcloneModuleResponseStatusCodeIsNotOKErrMsg  = "status code of response is not OK"
)

var (
	// 1604xxxx: Rclone Module

	// 16040000(status code of response is not OK)
	RcloneModuleResponseStatusCodeIsNotOKErr = tkErr.Error(RcloneModuleResponseStatusCodeIsNotOKErrCode, RcloneModuleResponseStatusCodeIsNotOKErrMsg)
)
