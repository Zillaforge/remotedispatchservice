package common

type SendMessageInput struct {
	Exchange  string
	QueueName string
	Header    *SendMessageHeader
	Body      []byte
}

type SendMessageHeader struct {
	MessageID  string `json:"messageId"`
	NumRetried int    `json:"numRetried"`

	// internal
	Timestamp string `json:"timestamp"`
}
