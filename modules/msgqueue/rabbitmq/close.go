package rabbitmq

func (p *RMQCore) Close() {
	_conn.Close()
}
