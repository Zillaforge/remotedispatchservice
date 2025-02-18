package executor

import (
	"RemoteDispatchService/executor/common"
	"RemoteDispatchService/executor/slurm_restful"
	"fmt"

	cnt "RemoteDispatchService/constants"

	"github.com/spf13/cast"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

var (
	_providerMap     = make(map[string]common.JobInterface)
	_providerTypeMap = make(map[string]string)
	_resourceMap     = make(map[string]common.ResourceInfo)
)

const _restfulCliType string = "restful/cli"

// Init the executor
func Init(providers interface{}) (err error) {
	initTheResourceInfo()
	// 初始化 Providers
	for _, provider := range cast.ToSlice(providers) {
		if provider == nil {
			continue
		}
		cfg := viper.New()
		cfg.MergeConfigMap(cast.ToStringMap(provider))
		switch {
		case !cfg.IsSet("name") || !cfg.IsSet("submission.type"):
			return tkErr.New(cnt.ServiceNameIsRequiredErr)
		case cfg.GetString("name") == "":
			return fmt.Errorf(cnt.ServiceNameIsRepeatedErrMsg)
		}
		switch cfg.GetString("submission.type") {
		case _restfulCliType:
			_providerMap[cfg.GetString("name")] = slurm_restful.New(&slurm_restful.Handler{
				ProviderName:     cfg.GetString("name"),
				Host:             cfg.GetString("submission.slurm_api_host"),
				UserGroup:        cfg.GetString("submission.usergroup"),
				Username:         cfg.GetString("submission.username"),
				Version:          cfg.GetString("submission.version"),
				Timeout:          cfg.GetInt("submission.timeout"),
				TokenTTL:         cfg.GetInt("submission.token_ttl"),
				PreScript:        cfg.GetString("submission.pre_script"),
				Partitions:       cfg.GetStringSlice("partitions"),
				ProviderWorkPath: cfg.GetString("transmission.path"),
				SSHInfo: slurm_restful.SSHInfo{
					Host:            cfg.GetString("host"),
					Username:        cfg.GetString("username"),
					Password:        cfg.GetString("password"),
					CertificatePath: cfg.GetString("private_key"),
					SudoMode:        cfg.GetBool("sudo_mode"),
				},
				ResourceMap: _resourceMap,
			})
			_providerTypeMap[cfg.GetString("name")] = _restfulCliType
		}
		zap.L().Info(fmt.Sprintf("Add provider: %s(name), %+v", cfg.GetString("name"), _providerMap[cfg.GetString("name")]))
	}
	return
}

func initTheResourceInfo() {
	for _, resource := range cast.ToSlice(mviper.Get("dispatch.resources")) {
		if resource == nil {
			continue
		}
		cfg := viper.New()
		cfg.MergeConfigMap(cast.ToStringMap(resource))
		switch {
		case !cfg.IsSet("name") || !cfg.IsSet("path"):
			panic(cnt.ServiceNameIsRequiredErr)
		case cfg.GetString("name") == "":
			panic(cnt.ServiceNameIsRepeatedErrMsg)
		}
		_resourceMap[cfg.GetString("name")] = common.ResourceInfo{
			Type: cfg.GetString("type"),
			Path: cfg.GetString("path"),
		}
	}

}

func GetProviderType(name string) (providerType string) {
	return _providerTypeMap[name]
}

func GetProvider(name string) (common.JobInterface, bool) {
	provider, exists := _providerMap[name]
	return provider, exists
}
