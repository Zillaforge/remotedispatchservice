package job

import (
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

type Method struct {
	pb.UnimplementedLogCRUDControllerServer
}

var _ pb.LogCRUDControllerServer = (*Method)(nil)
