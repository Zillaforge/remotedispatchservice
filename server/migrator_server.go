package server

import (
	auth "RemoteDispatchService/authentication"
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/logger"
	dpMod "RemoteDispatchService/modules/dispatch"
	dpPool "RemoteDispatchService/modules/dispatch/pool"
	"RemoteDispatchService/modules/lbmevents"
	"RemoteDispatchService/modules/msgqueue"
	mqCom "RemoteDispatchService/modules/msgqueue/common"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/services"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

func RunMigrator() {
	startMigrator()
	signActionForMigrator()
	stopMigrator()
}

func startMigrator() {
	prepareUpstreamServicesForMigrator()
	startUpstreamServicesForMigrator()
	prepareMigratorServer()
	startMigratorServer()
}

func stopMigrator() {
	stopMigratorServer()
	stopUpstreamServicesForMigrator()
}

func prepareUpstreamServicesForMigrator() {
	{ // logger
		// 初始化 Logger
		logger.Init(fmt.Sprintf("%s_migrator.log", mviper.GetString("RemoteDispatchService.instance")))
	}
	{ // tracer (jaeger)
		if mviper.GetBool("RemoteDispatchService.tracer.enable") {
			tracer.Init(&tracer.Config{
				ServiceName: mviper.GetString("RemoteDispatchServiceMigrator.instance"),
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
		// 初始化 Rclone
		rclone.Init(mviper.GetStringSlice("rclone.hosts"))
	}
}

func startUpstreamServicesForMigrator() {}

func prepareMigratorServer() {
	// 初始化 RDS gRPC Connection
	rds.Init(rds.PoolProvider{
		Mode: rds.TCPMode,
		TCPProvider: rds.TCPProvider{
			Hosts: mviper.GetStringSlice("RemoteDispatchServiceMigrator.core_grpc.hosts"),
			TLS: rds.TLSConfig{
				Enable:   mviper.GetBool("RemoteDispatchServiceMigrator.core_grpc.tls.enable"),
				CertPath: mviper.GetString("RemoteDispatchServiceMigrator.core_grpc.tls.cert_path"),
			},
			ConnPerHost: mviper.GetInt("RemoteDispatchServiceMigrator.core_grpc.connection_per_host"),
		},
	})

	// 初始化 Dispatcher
	if err := dpMod.Init(
		mviper.Get("dispatch.resources"),
		mviper.Get("dispatch.providers"),
		mviper.GetStringSlice("RemoteDispatchService.scopes.allow_namespaces"),
	); err != nil {
		fmt.Println(tkErr.New(cnt.ServerInternalServerErr))
		os.Exit(1)
	}
	// 初始化 Dispatch Pool
	dpPool.InitPool(
		mviper.GetInt("dispatch.max_workers"),
		mviper.GetInt("dispatch.max_capacity"),
	)

	{ // services
		// 初始化 Services
		if err := services.InitServices(); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr).WithInner(err))
			os.Exit(1)
		}
	}

	{ // authentication
		auth.Init(mviper.GetString("authentication.service"))
	}

	// 啟動 LBM
	lbmevents.Init()
}

func startMigratorServer() {
	queues := mviper.GetStringSlice("message_queue.event.queues")
	var consumerNum int = 1
	switch mviper.GetString("message_queue.provider") {
	case "rabbitmq":
		consumerNum = mviper.GetInt("message_queue.rabbitmq.consumer_connection_num") * mviper.GetInt("message_queue.rabbitmq.channel_num")
	}
	for i := 0; i < consumerNum; i++ {
		queueName := queues[i%len(queues)]
		consumeInput := &mqCom.ConsumeInput{
			ID:          fmt.Sprintf("%d", i),
			QueueName:   queueName,
			MessageFunc: migratorEngine(queueName),
		}
		go msgqueue.Use().Consume(tracer.StartEntryContext(tracer.EmptyRequestID), consumeInput)
	}
}

func signActionForMigrator() {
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
				stopMigrator()
				startMigrator()
			default:
				fmt.Println("Other Signal ", sign)
				return
			}
		}
	}
}

func stopMigratorServer() {
	msgqueue.Close()
	dpPool.Close()
}

func stopUpstreamServicesForMigrator() {
	tracer.Shutdown()
}
