package common

type MTSHeader struct {
	MessageID  string `json:"messageId"`
	NumRetried int    `json:"numRetried"`
}

type MTSResponse struct {
	MessageID string `json:"messageId"`
}
