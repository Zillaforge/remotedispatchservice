package configs

import (
	cnt "RemoteDispatchService/constants"
	"fmt"

	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func InitMigrator() {
	mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", "Proxy", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	mviper.SetDefault("RemoteDispatchServiceMigrator.instance", fmt.Sprintf("%s-Migrator", cnt.PascalCaseName), "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceMigrator.core_grpc.hosts", []string{"pegasus-cloud-rds:5108"}, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceMigrator.core_grpc.tls.enable", false, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceMigrator.core_grpc.tls.cert_path", "/root/server-csr/RDS.pem", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceMigrator.core_grpc.connection_per_host", 3, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
}
