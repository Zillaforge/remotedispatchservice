package eventconsume

import (
	eventConsumeCom "RemoteDispatchService/modules/eventconsume/common"
	"RemoteDispatchService/modules/eventconsume/redis/sentinel"
	redisCtlConsumer "RemoteDispatchService/server/event_router"
	"RemoteDispatchService/services"
	"fmt"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

type Provider interface {
	StartConsumer(input *eventConsumeCom.StartConsumerInput)
}

var provider Provider

const (
	_empty         string = "empty"
	_redisSentinel string = "redis_sentinel"
	_fromIAM       string = "FromIAM"
	_fromRDS       string = "FromRDS"
)

func New(service string) {
	if service == _empty {
		zap.L().Info("disable consume events")
		return
	}
	zap.L().Info(fmt.Sprintf("enable consume events : %s", service))
	kind := service
	if services.ServiceMap[service] != nil {
		kind = services.ServiceMap[service].Kind
		zap.L().Info(fmt.Sprintf("EventConsume is %s(%s) service mode", kind, service))
	}
	switch kind {
	case _redisSentinel:
		provider = sentinel.New(&sentinel.Input{
			Channels: mviper.GetStringSlice("event_consume.channels"),
		}, sentinel.WithServiceName(service))
		provider.StartConsumer(&eventConsumeCom.StartConsumerInput{
			Routers: map[string]func(message interface{}){
				_fromIAM: redisCtlConsumer.IAMConsumerRouter,
				_fromRDS: redisCtlConsumer.RDSConsumerRouter,
			},
		})
	default:
		panic(fmt.Errorf("event consumer does not support %s mode", kind))
	}
}

// Use returns eventconsume instance which is created by eventconsume.New() function
func Use() Provider {
	return provider
}

// Replace replaces global provider by p
func Replace(p Provider) {
	provider = p
}
