package consumer

import (
	"RemoteDispatchService/modules/msgqueue"
	"encoding/json"

	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type MessageRawData struct {
	Method string      `json:"method"`
	Action string      `json:"action"`
	Body   interface{} `json:"body"`
}

func ParseMessageBody(c *msgqueue.Context) error {
	var (
		funcName = tkUtils.NameOfFunction().String()
	)
	ctx, f := tracer.StartWithContext(c, funcName)
	defer f(
		tracer.Attributes{
			"rawBody": c.RawBody,
		},
	)

	data := &MessageRawData{}
	json.Unmarshal(c.RawBody, data)

	c.AddMethod(data.Method)
	c.AddRoute(data.Action)
	c.Set(tracer.TracerContext, ctx)

	return nil
}
