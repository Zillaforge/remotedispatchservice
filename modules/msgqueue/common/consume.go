package common

import cliCom "github.com/Zillaforge/pegasusmsgqueueclient/msgqueue/common"

type ConsumeInput struct {
	ID          string
	QueueName   string
	MessageFunc func(cliCom.Headers, cliCom.Body) error
}
