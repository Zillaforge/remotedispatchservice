package consumer

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/msgqueue"
	"context"

	"go.opentelemetry.io/otel"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

// MessageIDGenerator ...
func MessageIDGenerator(c *msgqueue.Context) error {
	messageID := tkUtils.GenRequestID("")
	//lint:ignore SA1029 ...
	c.Set(tracer.TracerContext, context.WithValue(context.Background(), tracer.RequestID, messageID))
	f := startWithMsgContext(c, "Remote Dispatch Service Migrator")
	defer f(
		tracer.Attributes{
			cnt.MessageID: messageID,
		},
	)
	c.Set(cnt.RequestID, messageID)
	c.Set(cnt.MessageID, messageID)
	return nil
}

func startWithMsgContext(c *msgqueue.Context, funcName string) (endFunc func(params tracer.Attributes)) {
	ctx, span := otel.Tracer(mviper.GetString("RemoteDispatchServiceMigrator.instance")).Start(
		c.MustGet(tracer.TracerContext).(context.Context),
		funcName,
	)
	c.Set(tracer.TracerContext, ctx)
	span.SetName(funcName)
	return func(params tracer.Attributes) {
		span.SetAttributes(
			tracer.AttrsHandler(params)...,
		)
		span.End()
	}
}
