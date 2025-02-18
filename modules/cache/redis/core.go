package redis

import (
	"RemoteDispatchService/services"

	"github.com/go-redis/redis/v8"
)

type RedisProvider struct {
	client *redis.Client
	_      struct{}
}

type NewInput struct {
	MasterName       string
	SentinelAddrs    []string
	SentinelUsername string
	SentinelPassword string
	Username         string
	Password         string
	DB               int
	_                struct{}
}

const Name string = "redis_sentinel"

var _serviceName string = ""

type Option func()

func WithServiceName(name string) Option {
	return func() {
		_serviceName = name
	}
}

func New(input *NewInput, opts ...Option) (p *RedisProvider) {
	for _, opt := range opts {
		opt()
	}
	if services.ServiceMap[_serviceName] != nil {
		return &RedisProvider{
			client: services.ServiceMap[_serviceName].Conn.(*redis.Client),
		}
	}
	newFailoverClientInput := &redis.FailoverOptions{
		MasterName:       input.MasterName,
		SentinelAddrs:    input.SentinelAddrs,
		SentinelUsername: input.SentinelUsername,
		SentinelPassword: input.SentinelPassword,
		Username:         input.Username,
		Password:         input.Password,
		DB:               input.DB,
	}
	return &RedisProvider{
		client: redis.NewFailoverClient(newFailoverClientInput),
	}
}
