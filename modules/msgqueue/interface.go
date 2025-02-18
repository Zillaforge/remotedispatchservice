package msgqueue

import (
	msgCom "RemoteDispatchService/modules/msgqueue/common"
	"context"
)

type RMQFuncs interface {
	Consume(ctx context.Context, input *msgCom.ConsumeInput) (err error)
	SendMessage(ctx context.Context, input *msgCom.SendMessageInput) (output *msgCom.MTSResponse, err error)
	Close()
}
