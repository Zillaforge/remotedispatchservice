package configs

import (
	cnt "RemoteDispatchService/constants"
	"math"

	tkCfg "github.com/Zillaforge/toolkits/configs"
	"github.com/Zillaforge/toolkits/mviper"
)

func init() {
	mviper.SetDefault("version", cnt.Version, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("kind", cnt.PascalCaseName, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("location_id", getLocation(), "-", tkCfg.TypeSystem, tkCfg.RegionLocal)
	mviper.SetDefault("host_id", getHostname(), "-", tkCfg.TypeSystem, tkCfg.RegionLocal)

	mviper.SetDefault("RemoteDispatchService.developer", true, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchService.instance", cnt.PascalCaseName, "-", tkCfg.TypeLocal, tkCfg.RegionLocal)

	// http
	mviper.SetDefault("RemoteDispatchService.http.host", "0.0.0.0:8108", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.http.access_control.allow_origins", []string{"*"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.http.access_control.allow_credentials", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.http.access_control.allow_headers", []string{"Origin", "Content-Length", "Content-Type", "Authorization"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.http.access_control.allow_methods", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.http.access_control.expose_headers", []string{"host-id", "version-id", "location-id"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// grpc
	mviper.SetDefault("RemoteDispatchService.grpc.host", "0.0.0.0:5108", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	mviper.SetDefault("RemoteDispatchService.grpc.unix_socket.path", "/run/RemoteDispatchService.sock", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.grpc.unix_socket.conn_count", 20, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.grpc.write_buffer_size", 32*1024, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.grpc.read_buffer_size", 32*1024, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.grpc.max_receive_message_size", 1024*1024*4, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.grpc.max_send_message_size", math.MaxInt32, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.grpc.hosts", []string{"127.0.0.1:5108"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.grpc.conn_per_host", 3, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// tls
	mviper.SetDefault("RemoteDispatchService.tls.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.tls.cert_path", "/var/lib/ASUS/hcs/tls/cert.pem", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.tls.key_path", "/var/lib/ASUS/hcs/tls/cert-key.pem", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// tracer
	mviper.SetDefault("RemoteDispatchService.tracer.enable", false, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.tracer.host", "http://127.0.0.1:14268/api/traces", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.tracer.timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// log
	// system-log
	mviper.SetDefault("RemoteDispatchService.logger.system_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.system_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.system_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.system_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.system_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.system_log.mode", "error", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.system_log.show_in_console", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	// access-log
	mviper.SetDefault("RemoteDispatchService.logger.access_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.access_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.access_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.access_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.access_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.access_log.default_source_ip", "127.0.0.1", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	// event-log
	mviper.SetDefault("RemoteDispatchService.logger.event_consume_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.event_consume_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.event_consume_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.event_consume_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.event_consume_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	// job-creation
	mviper.SetDefault("RemoteDispatchService.logger.job_creation_log.path", "/var/log/ASUS/", "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.job_creation_log.max_size", 100, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.job_creation_log.max_backups", 5, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.job_creation_log.max_age", 10, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.logger.job_creation_log.compress", false, "-", tkCfg.TypeStale, tkCfg.RegionGlobal)

	// storage
	mviper.SetDefault("storage.provider", "mariadb", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.auto_migrate", true, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.host", "mariadb-galera.pegasus-system:3306", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.account", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.password", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.name", "pt", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.timeout", 5, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.max_open_conns", 150, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.conn_max_lifetime", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("storage.mariadb.max_idle_conns", 150, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// authentication
	mviper.SetDefault("authentication.service", "", "-", tkCfg.TypeLocal, tkCfg.RegionLocal)
	// services
	mviper.SetDefault("services", []interface{}{}, "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	// Event consume
	mviper.SetDefault("event_consume.service", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("event_consume.channels", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// cryptography
	mviper.SetDefault("RemoteDispatchService.cryptography.support_type", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.cryptography.default_type", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.cryptography.default_encrypted", "", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// plugins
	mviper.SetDefault("event_publish.plugins", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// dispatch
	mviper.SetDefault("dispatch.migrator_rules.default.input", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.migrator_rules.default.output", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.migrator_rules.public.input", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.migrator_rules.public.output", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.migrator_rules.private.input", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.migrator_rules.private.output", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.provider_rules.default", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.provider_rules.public", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.provider_rules.private", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.providers", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.resources", []interface{}{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.max_workers", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.max_capacity", 1000, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("dispatch.system_path", "/mnt/system", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// scopes
	mviper.SetDefault("RemoteDispatchService.scopes.allow_namespaces", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.scopes.allow_providers", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.scopes.allow_partitions", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("RemoteDispatchService.scopes.availability_district", "default", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// cache
	mviper.SetDefault("cache.service", "empty", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// Message Queue Configuration
	mviper.SetDefault("message_queue.event.queues", []string{"remote-dispatch-service"}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.provider", "empty", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.account", "account", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.password", "password", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.host", "127.0.0.1:5672", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.manage_host", "127.0.0.1:15672", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.rpc_timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.vhost", "/", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.operation_connection_num", 2, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.channel_num", 1, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.replica_num", 0, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("message_queue.rabbitmq.consumer_connection_num", 1, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// rclone
	mviper.SetDefault("rclone.hosts", []string{}, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// metering service
	mviper.SetDefault("metering_service.account", "account", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.password", "password", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.host", "127.0.0.1:5672", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.manage_host", "127.0.0.1:15672", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.rpc_timeout", 10, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.vhost", "/", "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.operation_connection_num", 2, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.channel_num", 1, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.replica_num", 0, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)
	mviper.SetDefault("metering_service.consumer_connection_num", 1, "-", tkCfg.TypeRestart, tkCfg.RegionGlobal)

	// littlebell
	mviper.SetDefault("littlebell.arn", "arn:aws:sns:default:14735dfa-5553-46cc-b4bd-405e711b223f:lbm-svc-event-publish-topic", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	mviper.SetDefault("littlebell.host", "http://sns-service.pegasus-system:8092", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	mviper.SetDefault("littlebell.region", "default", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	mviper.SetDefault("littlebell.access_key", "", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	mviper.SetDefault("littlebell.secret_key", "", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	mviper.SetDefault("littlebell.credential.project_id", "", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
	mviper.SetDefault("littlebell.credential.user_id", "", "-", tkCfg.TypeLocal, tkCfg.RegionGlobal)
}
