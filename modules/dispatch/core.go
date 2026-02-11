package dispatch

import (
	cnt "RemoteDispatchService/constants"
	dpCom "RemoteDispatchService/modules/dispatch/common"
	jresMod "RemoteDispatchService/modules/jobresource"
	resMod "RemoteDispatchService/modules/resource"
	"fmt"

	"github.com/spf13/cast"
	"github.com/spf13/viper"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
)

func Init(resources, providers interface{}, allowedNamespace []string) (err error) {
	// 初始化 resources
	for _, resource := range cast.ToSlice(resources) {
		if resource == nil {
			continue
		}
		cfg := viper.New()
		cfg.MergeConfigMap(cast.ToStringMap(resource))
		switch {
		case !cfg.IsSet("name") || !cfg.IsSet("type"):
			return tkErr.New(cnt.ServiceNameIsRequiredErr)
		case cfg.GetString("name") == "":
			return fmt.Errorf(cnt.ServiceNameIsRepeatedErrMsg)
		}
		switch cfg.GetString("type") {
		case dpCom.RegistryType:
			dpCom.AddResource(cfg.GetString("name"), &dpCom.Registry{
				Name:                   cfg.GetString("name"),
				Host:                   cfg.GetString("host"),
				Username:               cfg.GetString("username"),
				Password:               cfg.GetString("password"),
				DockerDaemonSocketPath: cfg.GetString("docker_daemon_socket_path"),
				Path:                   cfg.GetString("path"),
			})
		case dpCom.LocalType:
			dpCom.AddResource(cfg.GetString("name"), &dpCom.Local{
				Name: cfg.GetString("name"),
				Path: cfg.GetString("path"),
			})
		}
		zap.L().Info(fmt.Sprintf("Add resource: %s(name), %+v", cfg.GetString("name"), dpCom.GetResource(cfg.GetString("name"))))
	}

	// 初始化 Providers
	for _, provider := range cast.ToSlice(providers) {
		if provider == nil {
			continue
		}
		cfg := viper.New()
		cfg.MergeConfigMap(cast.ToStringMap(provider))
		switch {
		case !cfg.IsSet("name") || !cfg.IsSet("transmission.type"):
			return tkErr.New(cnt.ServiceNameIsRequiredErr)
		case cfg.GetString("name") == "":
			return fmt.Errorf(cnt.ServiceNameIsRepeatedErrMsg)
		}
		switch cfg.GetString("transmission.type") {
		case dpCom.SFTPType:
			dpCom.AddProvider(cfg.GetString("name"), &dpCom.SFTP{
				Name:     cfg.GetString("name"),
				Host:     cfg.GetString("host"),
				Username: cfg.GetString("username"),
				KeyFile:  cfg.GetString("private_key"),
				Path:     cfg.GetString("transmission.path"),
			})
		}
		zap.L().Info(fmt.Sprintf("Add provider: %s(name), %+v", cfg.GetString("name"), dpCom.GetProvider(cfg.GetString("name"))))
	}

	if len(allowedNamespace) == 0 {
		allowedNamespace = append(allowedNamespace, "default")
	}

	for _, namespace := range allowedNamespace {
		// TODO: 待後續優化
		var contains bool = false
		for _, mvKey := range mviper.AllKeys() {
			if fmt.Sprintf("dispatch.migrator_rules.%s.input", namespace) == mvKey {
				contains = true
				break
			}
		}
		ruleNamespace := namespace
		if !contains {
			namespace = "default"
		}
		for _, migratorInput := range mviper.GetStringSlice(fmt.Sprintf("dispatch.migrator_rules.%s.input", namespace)) {
			if dpCom.GetResource(migratorInput) == nil {
				zap.L().Error(fmt.Sprintf(cnt.DispatchModuleResourceNotFoundErrMsg, migratorInput))
				return tkErr.New(cnt.DispatchModuleResourceNotFoundErr, migratorInput)
			}
			for _, providerInput := range mviper.GetStringSlice(fmt.Sprintf("dispatch.provider_rules.%s", namespace)) {
				if dpCom.GetProvider(providerInput) == nil {
					zap.L().Error(fmt.Sprintf(cnt.DispatchModuleProviderNotFoundErrMsg, providerInput))
					return tkErr.New(cnt.DispatchModuleProviderNotFoundErr, providerInput)
				}
				switch provider := dpCom.GetProvider(providerInput).(type) {
				case *dpCom.SFTP:
					switch resource := dpCom.GetResource(migratorInput).(type) {
					case *dpCom.Local:
						resMod.AddRule(resMod.MigrateMeta{
							Name:      fmt.Sprintf("%s_to_%s", migratorInput, providerInput),
							Namespace: ruleNamespace,
						}, &resMod.MigrateInfo{
							Source:      resource,
							Destination: provider,
						})
					case *dpCom.Registry:
						resMod.AddRule(resMod.MigrateMeta{
							Name:      fmt.Sprintf("%s_to_%s", migratorInput, providerInput),
							Namespace: ruleNamespace,
						}, &resMod.MigrateInfo{
							Source:      resource,
							Destination: provider,
						})
					}
				}
			}
		}
		for _, migratorOutput := range mviper.GetStringSlice(fmt.Sprintf("dispatch.migrator_rules.%s.output", namespace)) {
			for _, providerInput := range mviper.GetStringSlice(fmt.Sprintf("dispatch.provider_rules.%s", namespace)) {
				switch provider := dpCom.GetProvider(providerInput).(type) {
				case *dpCom.SFTP:
					switch resource := dpCom.GetResource(migratorOutput).(type) {
					case *dpCom.Local:
						jresMod.AddRule(jresMod.MigrateMeta{
							Name:      fmt.Sprintf("%s_to_%s", providerInput, migratorOutput),
							Namespace: ruleNamespace,
						}, &jresMod.MigrateInfo{
							Source:      provider,
							Destination: resource,
						})
					}
				}
			}
		}
	}
	return nil
}
