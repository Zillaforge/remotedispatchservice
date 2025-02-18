package authentication

import (
	authCom "RemoteDispatchService/authentication/common"
	iamAuth "RemoteDispatchService/authentication/iam"
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/services"

	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/memkvdb"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

var _provider authCom.Provider

const _iam string = "iam"

func Init(serviceName string) (err error) {
	memkvdb.Init()

	switch services.ServiceMap[mviper.GetString("authentication.service")].Kind {
	case _iam:
		_provider = iamAuth.New(nil,
			iamAuth.WithServiceName(mviper.GetString("authentication.service")),
		)
	default:
		return tkErr.New(cnt.AuthThisAuthenticationTypeIsNotSupportedErr)
	}
	return nil
}

func Use() (provider authCom.Provider) {
	return _provider
}

// Replace replaces global provider by p
func Replace(provider authCom.Provider) {
	_provider = provider
}
