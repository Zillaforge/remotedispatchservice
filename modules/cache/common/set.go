package common

import "time"

type SetInput struct {
	Key   string
	Value []byte
	TTL   time.Duration
	_     struct{}
}
