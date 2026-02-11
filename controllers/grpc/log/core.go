package job

import (
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
)

type Method struct {
	pb.UnimplementedLogCRUDControllerServer
}

var _ pb.LogCRUDControllerServer = (*Method)(nil)
