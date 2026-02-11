package server

import (
	midCon "RemoteDispatchService/middlewares/consumer"
	"RemoteDispatchService/modules/msgqueue"

	"github.com/Zillaforge/pegasusmsgqueueclient/msgqueue/common"
)

func migratorEngine(queueName string) func(common.Headers, common.Body) error {
	engine := msgqueue.NewEngine()
	engine.Use(midCon.MessageIDGenerator)
	engine.Use(midCon.ParseMessageBody)
	root := engine.Group("")
	enableEventRouter(root)

	return engine.Consume(queueName)
}
