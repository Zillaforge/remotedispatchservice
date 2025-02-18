package rabbitmq

import (
	cnt "RemoteDispatchService/constants"
	"encoding/json"

	mq "pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue"

	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/common"
	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/rabbitmq"
	"pegasus-cloud.com/aes/pegasusmsgqueueclient/msgqueue/rabbitmq/core"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

type RMQCore struct {
	queueName string
	conn      *mq.Handler
	_         struct{}
}

type NewInput struct {
	_ struct{}
}

var _conn *mq.Handler

const queueName = "remote-dispatch-service"

func New() (p *RMQCore) {
	_conn = connect()
	setupConsumer()
	setupQueue()
	return &RMQCore{
		queueName: queueName,
		conn:      _conn,
	}
}

func connect() (conn *mq.Handler) {
	c := mq.New(
		&rabbitmq.Provider{
			AMQP: core.AMQP{
				Kind:                   cnt.Kind,
				Account:                mviper.GetString("message_queue.rabbitmq.account"),
				Password:               mviper.GetString("message_queue.rabbitmq.password"),
				Host:                   mviper.GetString("message_queue.rabbitmq.host"),
				ManageHost:             mviper.GetString("message_queue.rabbitmq.manage_host"),
				Timeout:                mviper.GetInt("message_queue.rabbitmq.timeout"),
				Vhost:                  mviper.GetString("message_queue.rabbitmq.vhost"),
				OperationConnectionNum: mviper.GetInt("message_queue.rabbitmq.operation_connection_num"),
				ConsumerConnectionNum:  mviper.GetInt("message_queue.rabbitmq.consumer_connection_num"),
				ChannelNum:             mviper.GetInt("message_queue.rabbitmq.channel_num"),
				ReplicaNum:             mviper.GetInt("message_queue.rabbitmq.replica_num"),
				ShardingNum:            0,
			},
		},
	)
	return &c
}

func setupConsumer() {
	if mviper.GetInt("message_queue.rabbitmq.replica_num") > 0 {
		_conn.Queue().EnableHaMode("", rabbitmq.QueueType, mviper.GetInt("message_queue.rabbitmq.replica_num"))
	}
}

func setupQueue() {
	_conn.Queue().SetupRoutingMap(
		cnt.QueueExchange, "direct",
		func() []common.RoutingMap {
			rMap := []common.RoutingMap{}
			for _, queue := range mviper.GetStringSlice("message_queue.event.queues") {
				rMap = append(rMap, common.RoutingMap{
					QueueName:  queue,
					RoutingKey: queue,
				})
			}
			return rMap
		}(),
	)
}

func (r *RMQCore) toMap(v interface{}) (hmap map[string]interface{}) {
	inrec, _ := json.Marshal(v)
	json.Unmarshal(inrec, &hmap)
	return
}
