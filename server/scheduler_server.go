package server

import (
	auth "RemoteDispatchService/authentication"
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/executor"
	"RemoteDispatchService/logger"
	dpMod "RemoteDispatchService/modules/dispatch"
	"RemoteDispatchService/modules/eventconsume"
	"RemoteDispatchService/modules/lbmevents"
	"RemoteDispatchService/modules/msgqueue"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/services"
	"RemoteDispatchService/tasks"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"github.com/Zillaforge/meteringtoolkits/metering"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/memkvdb"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
)

func RunScheduler() {
	startScheduler()
	signActionForScheduler()
	stopScheduler()
}

func startScheduler() {
	prepareUpstreamServicesForScheduler()
	startUpstreamServicesForScheduler()
	prepareSchedulerServer()
	startSchedulerServer()
}

func stopScheduler() {
	stopSchedulerServer()
	stopUpstreamServicesForScheduler()
}

func prepareUpstreamServicesForScheduler() {
	{ // logger
		// 初始化 Logger
		logger.Init(fmt.Sprintf("%s.log", mviper.GetString("RemoteDispatchService.instance")))
		// 初始化 Event Consume Logger
		logger.InitEventConsumeLogger(fmt.Sprintf("%s_eventconsume.log", mviper.GetString("RemoteDispatchService.instance")))
	}
	{ // tracer (jaeger)
		if mviper.GetBool("RemoteDispatchService.tracer.enable") {
			tracer.Init(&tracer.Config{
				ServiceName: mviper.GetString("RemoteDispatchServiceScheduler.instance"),
				Endpoint:    mviper.GetString("RemoteDispatchService.tracer.host"),
				Timeout:     mviper.GetInt("RemoteDispatchService.tracer.timeout"),
			})
		}
	}
	{ // message queue
		// 初始化 Message Queue
		msgqueue.Init(mviper.GetString("message_queue.provider"))
	}
	{
		// 初始化 memkvdb
		memkvdb.Init()
	}
	{
		// 初始化 Rclone
		rclone.Init(mviper.GetStringSlice("rclone.hosts"))
	}
}

func startUpstreamServicesForScheduler() {}

func prepareSchedulerServer() {
	// 初始化 RDS gRPC Connection
	rds.Init(rds.PoolProvider{
		Mode: rds.TCPMode,
		TCPProvider: rds.TCPProvider{
			Hosts: mviper.GetStringSlice("RemoteDispatchServiceScheduler.core_grpc.hosts"),
			TLS: rds.TLSConfig{
				Enable:   mviper.GetBool("RemoteDispatchServiceScheduler.core_grpc.tls.enable"),
				CertPath: mviper.GetString("RemoteDispatchServiceScheduler.core_grpc.tls.cert_path"),
			},
			ConnPerHost: mviper.GetInt("RemoteDispatchServiceScheduler.core_grpc.connection_per_host"),
		},
	})

	{ // services
		// 初始化 Services
		if err := services.InitServices(); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr).WithInner(err))
			os.Exit(1)
		}
	}

	{ // event consume
		eventconsume.New(mviper.GetString("event_consume.service"))
	}

	// 初始化 Dispatcher
	if err := dpMod.Init(
		mviper.Get("dispatch.resources"),
		mviper.Get("dispatch.providers"),
		mviper.GetStringSlice("RemoteDispatchService.scopes.allow_namespaces"),
	); err != nil {
		fmt.Println(tkErr.New(cnt.ServerInternalServerErr))
		os.Exit(1)
	}

	{ // executor init
		if err := executor.Init(
			mviper.Get("dispatch.providers"),
		); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr))
			os.Exit(1)
		}
	}

	{ // metering init
		metering.Init(&metering.AMQP{
			Account:                mviper.GetString("metering_service.account"),
			Password:               mviper.GetString("metering_service.password"),
			Host:                   mviper.GetString("metering_service.host"),
			ManageHost:             mviper.GetString("metering_service.manage_host"),
			Timeout:                mviper.GetInt("metering_service.timeout"),
			RPCTimeout:             mviper.GetInt("metering_service.rpc_timeout"),
			Vhost:                  mviper.GetString("metering_service.vhost"),
			OperationConnectionNum: mviper.GetInt("metering_service.operation_connection_num"),
			ChannelNum:             mviper.GetInt("metering_service.channel_num"),
			ReplicaNum:             mviper.GetInt("metering_service.replica_num"),
			ConsumerConnectionNum:  mviper.GetInt("metering_service.consumer_connection_num"),
		})
	}

	{ // authentication
		auth.Init(mviper.GetString("authentication.service"))
	}

	// 啟動 LBM
	lbmevents.Init()
}

func startSchedulerServer() {
	// 啟動定期同步 Resources
	tasks.InitSchedulerTasks()
}

func signActionForScheduler() {
	quit := make(chan os.Signal)
	//lint:ignore SA1017 ...
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGUSR2)
	//lint:ignore S1000 ...
	for {
		select {
		case sign := <-quit:
			switch sign {
			case syscall.SIGINT, syscall.SIGTERM:
				zap.L().Info("Shutdown Service.")
				return
			case syscall.SIGUSR2:
				stopScheduler()
				startScheduler()
			default:
				fmt.Println("Other Signal ", sign)
				return
			}
		}
	}
}

func stopSchedulerServer() {
	msgqueue.Close()
}

func stopUpstreamServicesForScheduler() {
	tracer.Shutdown()
}
