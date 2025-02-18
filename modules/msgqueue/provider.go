package msgqueue

import (
	"RemoteDispatchService/modules/msgqueue/rabbitmq"
	"fmt"
	"os"

	"go.uber.org/zap"
)

var _globalRMQClient RMQFuncs

func Init(kind string) {
	zap.L().Info(fmt.Sprintf("Message Queue Provider is %s", kind))
	switch kind {
	case "empty":
	case "rabbitmq":
		_globalRMQClient = rabbitmq.New()
	default:
		zap.L().Error(fmt.Sprintf("Message Queue Provider %s is not supported", kind))
		os.Exit(1)
	}
}

func Use() RMQFuncs {
	return _globalRMQClient
}

func Close() {
	_globalRMQClient.Close()
}
