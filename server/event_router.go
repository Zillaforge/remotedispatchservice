package server

import (
	eventCtl "RemoteDispatchService/controllers/consumer/event"
	"RemoteDispatchService/modules/msgqueue"
)

func enableEventRouter(rg *msgqueue.RouterGroup) {
	resourceGroup := rg.Group("/resources/:resource-id")
	{
		resourceGroup.POST("", eventCtl.SyncResource)
		resourceGroup.DELETE("", eventCtl.DeleteResource)
	}
	jobResourceGroup := rg.Group("/job-resource/:job-resource-id")
	{
		jobResourceGroup.POST("", eventCtl.SyncJobResource)
		jobResourceGroup.DELETE("", eventCtl.DeleteJobResource)
	}
	jobGroup := rg.Group("/job/:job-id")
	{
		jobGroup.DELETE("", eventCtl.DeleteJob)
	}
}
