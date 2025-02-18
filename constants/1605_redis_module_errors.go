package constants

import tkErr "pegasus-cloud.com/aes/toolkits/errors"

const (
	// 1605xxxx: Redis Module

	RedisModuleKeyNotFoundErrCode = 16050000
	RedisModuleKeyNotFoundErrMsg  = "key not found"
)

var (
	// 1605xxxx: Redis Module

	// 16050000(key not found)
	RedisModuleKeyNotFoundErr = tkErr.Error(RedisModuleKeyNotFoundErrCode, RedisModuleKeyNotFoundErrMsg)
)
