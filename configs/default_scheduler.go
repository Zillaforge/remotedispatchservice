package configs

import (
	cnt "RemoteDispatchService/constants"
	"fmt"

	tkCfg "pegasus-cloud.com/aes/toolkits/configs"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func InitScheduler() {
	mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", "Proxy", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	mviper.SetDefault("RemoteDispatchServiceScheduler.instance", fmt.Sprintf("%s-Scheduler", cnt.PascalCaseName), "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.core_grpc.hosts", []string{"pegasus-cloud-rds:5108"}, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.core_grpc.tls.enable", false, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.core_grpc.tls.cert_path", "/root/server-csr/RDS.pem", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.core_grpc.connection_per_host", 3, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.sync_resources.cron_expression", "0 */10 * * * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.check_resource_expired.cron_expression", "* * * * * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.sync_capacity.cron_expression", "0 */10 * * * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.update_job_status.cron_expression", "0 */10 * * * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.job_metering.cron_expression", "0 * * * * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.job_metering.metering_service.exchange", "mts", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.job_metering.metering_service.routing_key", "job_metering", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.resource_metering.cron_expression", "0 * * * * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.resource_metering.metering_service.exchange", "mts", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.resource_metering.metering_service.routing_key", "resource_metering", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchServiceScheduler.tasks.delete_garbages_in_providers.cron_expression", "0 0 0 1 * * *", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	// Event consume
	mviper.SetDefault("event_consume.service", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("event_consume.channels", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
}
