package server

import (
	auth "RemoteDispatchService/authentication"
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/eventpublish"
	epGRPC "RemoteDispatchService/eventpublish/grpc"
	"RemoteDispatchService/executor"
	"RemoteDispatchService/logger"
	midUnary "RemoteDispatchService/middlewares/unary"
	"RemoteDispatchService/modules/cache"
	_ "RemoteDispatchService/modules/fsmhandler/jobresource"
	_ "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/modules/msgqueue"
	"RemoteDispatchService/services"
	"RemoteDispatchService/storages"
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

var srvHTTP *http.Server
var srvGRPC *grpc.Server

func Run() {
	start()
	signAction()
	stop()
}

func start() {
	prepareUpstreamServices()
	startGRPCServer()
	startUpstreamServices()
	startHTTPServer()
}

func stop() {
	stopHTTPServer()
	stopGRPCServer()
	stopUpstreamServices()
}

func prepareUpstreamServices() {
	{ // logger
		// 初始化 Logger
		logger.Init(fmt.Sprintf("%s.log", mviper.GetString("RemoteDispatchService.instance")))
		// 初始化 Access Logger
		logger.InitAccessLogger(fmt.Sprintf("%s_access.log", mviper.GetString("RemoteDispatchService.instance")))
		// 初始化 job Creation Logger
		logger.InitJobCreationLogger(fmt.Sprintf("%s_job_creation.log", mviper.GetString("RemoteDispatchService.instance")))
	}

	{ // tracer (jaeger)
		if mviper.GetBool("RemoteDispatchService.tracer.enable") {
			tracer.Init(&tracer.Config{
				ServiceName: cnt.Kind,
				Endpoint:    mviper.GetString("RemoteDispatchService.tracer.host"),
				Timeout:     mviper.GetInt("RemoteDispatchService.tracer.timeout"),
			})
		}
	}

	{ // storages (database)
		storages.New(mviper.GetString("storage.provider"))

		// migrate database to migrate map latest version
		if mviper.GetBool("storage.auto_migrate") {
			if err := storages.Exec().AutoMigration(); err != nil {
				log.Fatal(err)
			}
		}
	}
	{
		// 建立系統目錄 logs 與 skeleton
		for _, path := range []string{
			filepath.Join(mviper.GetString("dispatch.system_path"), "logs"),
			filepath.Join(mviper.GetString("dispatch.system_path"), "skeleton"),
		} {
			if _, statErr := os.Stat(path); statErr != nil {
				if os.IsNotExist(statErr) {
					if mkdirErr := os.Mkdir(path, 0755); mkdirErr != nil {
						fmt.Println(mkdirErr)
						os.Exit(1)
					}
				}
			}
		}
	}
}

func startUpstreamServices() {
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

	{
		// Initialize all of event publish plugins
		eventpublish.InitAllPlugins()
	}

	{ // 初始化 Cache
		cache.Init(mviper.GetString("cache.service"))
	}

	{ // message queue
		// 初始化 Message Queue
		msgqueue.Init(mviper.GetString("message_queue.provider"))
	}

	{ // executor init
		if err := executor.Init(
			mviper.Get("dispatch.providers"),
		); err != nil {
			fmt.Println(tkErr.New(cnt.ServerInternalServerErr))
			os.Exit(1)
		}
	}
}

func startGRPCServer() {
	zap.L().Info(serverStartInfo("GRPC", mviper.GetString("RemoteDispatchService.grpc.host"), mviper.GetBool("RemoteDispatchService.tls.enable")))

	lis, err := net.Listen("tcp", mviper.GetString("RemoteDispatchService.grpc.host"))
	if err != nil {
		zap.L().Error(fmt.Sprintf("failed to listen of GRPC Port: %v, %s", err, mviper.GetString("RemoteDispatchService.grpc.host")))
	}
	grpcOptions := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(tracer.RequestIDParser(), midUnary.ActionParser()),
		grpc.UnaryInterceptor(tracer.NewGRPCUnaryServerInterceptor()),
		grpc.WriteBufferSize(mviper.GetInt("RemoteDispatchService.grpc.write_buffer_size")),
		grpc.ReadBufferSize(mviper.GetInt("RemoteDispatchService.grpc.read_buffer_size")),
		grpc.MaxRecvMsgSize(mviper.GetInt("RemoteDispatchService.grpc.max_receive_message_size")),
		grpc.MaxSendMsgSize(mviper.GetInt("RemoteDispatchService.grpc.max_send_message_size")),
	}

	if mviper.GetBool("RemoteDispatchService.tls.enable") {
		c, err := credentials.NewServerTLSFromFile(mviper.GetString("RemoteDispatchService.tls.cert_path"), mviper.GetString("RemoteDispatchService.tls.key_path"))
		if err != nil {
			log.Fatalf("credentials.NewServerTLSFromFile err: %v", err)
		}
		grpcOptions = append(grpcOptions, grpc.Creds(c))
	}

	srvGRPC = grpc.NewServer(grpcOptions...)
	grpcRouters(srvGRPC)
	go func() {
		if err := srvGRPC.Serve(lis); err != nil {
			zap.L().Error(fmt.Sprintf("failed to GRPC Server: %v", err))
		}
	}()
	os.Remove(mviper.GetString("RemoteDispatchService.grpc.unix_socket.path"))
	lis2, err := net.Listen("unix", mviper.GetString("RemoteDispatchService.grpc.unix_socket.path"))
	if err != nil {
		zap.L().Error(fmt.Sprintf("failed to listen of GRPC Port: %v, %s", err, mviper.GetString("RemoteDispatchService.grpc.host")))
	}
	go func() {
		if err := srvGRPC.Serve(lis2); err != nil {
			zap.L().Error(fmt.Sprintf("failed to GRPC Server: %v", err))
		}
	}()
	rds.Init(rds.PoolProvider{
		Mode: rds.UnixMode,
		UnixProvider: rds.UnixProvider{
			SocketPath: mviper.GetString("RemoteDispatchService.grpc.unix_socket.path"),
			ConnCount:  mviper.GetInt("RemoteDispatchService.grpc.unix_socket.conn_count"),
		},
		WriteBufferSize:       mviper.GetInt("RemoteDispatchService.grpc.write_buffer_size"),
		ReadBufferSize:        mviper.GetInt("RemoteDispatchService.grpc.read_buffer_size"),
		MaxReceiveMessageSize: mviper.GetInt("RemoteDispatchService.grpc.max_receive_message_size"),
		MaxSendMessageSize:    mviper.GetInt("RemoteDispatchService.grpc.max_send_message_size"),
	})
}

func startHTTPServer() {
	zap.L().Info(serverStartInfo("HTTP",
		mviper.GetString("RemoteDispatchService.http.host"),
		mviper.GetBool("RemoteDispatchService.tls.enable")))

	if mviper.GetBool("RemoteDispatchService.tls.enable") {
		srvHTTP = &http.Server{
			Addr:    mviper.GetString("RemoteDispatchService.http.host"),
			Handler: router(),
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
				MaxVersion: tls.VersionTLS13,
			},
		}
		go func() {
			if err := srvHTTP.ListenAndServeTLS(
				mviper.GetString("RemoteDispatchService.tls.cert_path"),
				mviper.GetString("RemoteDispatchService.tls.key_path")); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	} else {
		srvHTTP = &http.Server{
			Addr:    mviper.GetString("RemoteDispatchService.http.host"),
			Handler: router(),
		}
		go func() {
			if err := srvHTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatalf("listen: %s\n", err)
			}
		}()
	}
}

func signAction() {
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
				stop()
				start()
			default:
				fmt.Println("Other Signal ", sign)
				return
			}
		}
	}
}

func stopHTTPServer() {
	srvHTTP.Shutdown(context.Background())
}
func stopGRPCServer() {
	srvGRPC.Stop()
}
func stopUpstreamServices() {
	epGRPC.ClosePlugins()
	tracer.Shutdown()
}

func serverStartInfo(serverName, host string, tlsEnable bool) string {
	tls := "disabled"
	if tlsEnable {
		tls = "enabled"
	}
	return fmt.Sprintf("%s server started at %s and TLS is %s", serverName, host, tls)
}
