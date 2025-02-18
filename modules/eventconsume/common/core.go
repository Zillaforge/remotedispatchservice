package common

type Data struct {
	Action   string            `json:"action"`
	Metadata map[string]string `json:"metadata"`
	Request  interface{}       `json:"request"`
	Response interface{}       `json:"response"`
}

type StartConsumerInput struct {
	Routers map[string]func(conmessage interface{})
}
