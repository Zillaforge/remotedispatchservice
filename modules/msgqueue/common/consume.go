package common

import cliCom "pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/common"

type ConsumeInput struct {
	ID          string
	QueueName   string
	MessageFunc func(cliCom.Headers, cliCom.Body) error
}
