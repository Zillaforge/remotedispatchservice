package server

import (
	ctlFlavor "RemoteDispatchService/controllers/grpc/flavor"
	ctlJob "RemoteDispatchService/controllers/grpc/job"
	ctlJobResource "RemoteDispatchService/controllers/grpc/jobresource"
	ctlJobResourceUsage "RemoteDispatchService/controllers/grpc/jobresourceusage"
	ctlLog "RemoteDispatchService/controllers/grpc/log"
	ctlResource "RemoteDispatchService/controllers/grpc/resource"
	ctlSkeleton "RemoteDispatchService/controllers/grpc/skeleton"
	ctlTask "RemoteDispatchService/controllers/grpc/task"
	ctlTaskResourceMountRelation "RemoteDispatchService/controllers/grpc/taskresourcemountrelation"

	"google.golang.org/grpc"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
)

func grpcRouters(srv *grpc.Server) {
	pb.RegisterResourceCRUDControllerServer(srv, new(ctlResource.Method))
	pb.RegisterFlavorCRUDControllerServer(srv, new(ctlFlavor.Method))
	pb.RegisterSkeletonCRUDControllerServer(srv, new(ctlSkeleton.Method))
	pb.RegisterJobCRUDControllerServer(srv, new(ctlJob.Method))
	pb.RegisterTaskCRUDControllerServer(srv, new(ctlTask.Method))
	pb.RegisterTaskResourceMountRelationCRUDControllerServer(srv, new(ctlTaskResourceMountRelation.Method))
	pb.RegisterJobResourceUsageCRUDControllerServer(srv, new(ctlJobResourceUsage.Method))
	pb.RegisterJobResourceCRUDControllerServer(srv, new(ctlJobResource.Method))
	pb.RegisterLogCRUDControllerServer(srv, new(ctlLog.Method))
}
