package cache

import (
	cnt "RemoteDispatchService/constants"
	proCom "RemoteDispatchService/modules/cache/common"
	"RemoteDispatchService/modules/cache/redis"
	"RemoteDispatchService/services"

	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

var _provider proCom.ProgressInterface

func Init(serviceName string) (err error) {
	switch services.ServiceMap[mviper.GetString("cache.service")].Kind {
	case redis.Name:
		_provider = redis.New(nil,
			redis.WithServiceName(mviper.GetString("cache.service")),
		)
	default:
		return tkErr.New(cnt.ModuleInternalServerErr)
	}
	return nil
}

func Use() (provider proCom.ProgressInterface) {
	return _provider
}
