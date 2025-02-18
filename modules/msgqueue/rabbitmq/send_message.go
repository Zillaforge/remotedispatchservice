package rabbitmq

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/msgqueue/common"
	msgCom "RemoteDispatchService/modules/msgqueue/common"
	"RemoteDispatchService/utility"
	"context"
	"time"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (r *RMQCore) SendMessage(ctx context.Context, input *msgCom.SendMessageInput) (resp *msgCom.MTSResponse, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})

	if input.Header == nil {
		input.Header = &common.SendMessageHeader{}
	}
	input.Header.Timestamp = time.Now().Format(time.RFC3339)

	// send message to rabbitmq
	if err = r.conn.Queue().SendMessage(input.Exchange, input.QueueName, input.Header.MessageID, input.Body, r.toMap(input.Header)); err != nil {
		zap.L().With(
			zap.String(cnt.Module, "r.conn.Queue().SendMessage(...)"),
			zap.String(cnt.MessageID, input.Header.MessageID),
			zap.Any("input", input),
			zap.String("requestID", requestID),
		).Error(err.Error())
		err = tkErr.New(cnt.ModuleInternalServerErr).WithInner(err)
		return nil, err
	}

	resp = &common.MTSResponse{
		MessageID: input.Header.MessageID,
	}
	return resp, nil
}
