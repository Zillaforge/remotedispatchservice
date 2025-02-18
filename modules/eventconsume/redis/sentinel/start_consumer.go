package sentinel

import (
	eventConsumeCom "RemoteDispatchService/modules/eventconsume/common"
	"context"

	"github.com/go-redis/redis/v8"
)

func (h *Handler) StartConsumer(input *eventConsumeCom.StartConsumerInput) {
	for _, channel := range h.channels {
		ch := h.conn.Subscribe(context.Background(), channel).Channel()
		router := input.Routers[channel]
		go func(c <-chan *redis.Message) {
			for {
				router((<-c).Payload)
			}
		}(ch)
	}
}
