package rabbitmq

import (
	cnt "RemoteDispatchService/constants"
	msgCom "RemoteDispatchService/modules/msgqueue/common"
	"RemoteDispatchService/utility"
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (r *RMQCore) Consume(ctx context.Context, input *msgCom.ConsumeInput) (err error) {
	_, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})
	for {
		func() {
			defer utility.Recovery()
			if err := r.conn.Queue().ConsumeWithFunc(input.QueueName, false, input.MessageFunc); err != nil {
				zap.L().With(
					zap.String(cnt.Module, "mqExec.MsgHandler().Queue().ConsumeWithFunc"),
					zap.String(input.QueueName, input.QueueName),
				).Warn(fmt.Sprintf("consumer is closed: %v", err))
			}
			time.Sleep(5 * time.Second)
		}()
	}
}
