package fsmhandler

import (
	"RemoteDispatchService/utility/fsm"
	"context"
)

var (
	ResourceFSM    fsm.Method
	JobResourceFSM fsm.Method
)

type Context string

func (c Context) Get(ctx context.Context) string {
	v := ctx.Value(c)
	if v == nil {
		return ""
	}
	return v.(string)
}

func (c Context) String() string {
	return string(c)
}

type (
	ErrMessage   string
	ErrorMessage struct {
		Message ErrMessage `json:"message"`
	}
	Extra struct {
		ErrorMessage *ErrorMessage `json:"error"`
	}
)
