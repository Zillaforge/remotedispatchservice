package server

import (
	cnt "RemoteDispatchService/constants"
	apiAdminFlavorCtl "RemoteDispatchService/controllers/api/admin/flavor"
	apiAdminJobCtl "RemoteDispatchService/controllers/api/admin/job"
	apiAdminLogCtl "RemoteDispatchService/controllers/api/admin/log"
	apiAdminResourceCtl "RemoteDispatchService/controllers/api/admin/resource"
	apiAdminSkeletonCtl "RemoteDispatchService/controllers/api/admin/skeleton"
	apiAdminTaskCtl "RemoteDispatchService/controllers/api/admin/task"
	apiSysCtl "RemoteDispatchService/controllers/api/system"
	mid "RemoteDispatchService/middlewares/api"
	"fmt"

	"github.com/gin-gonic/gin"
	pbac "pegasus-cloud.com/aes/toolkits/pbac/gin"
)

func enableAdminRemoteDispatchServiceRouter(rg *gin.RouterGroup) {
	rg.Use(mid.VerifyAdminAuthentication)
	system := rg.Group("system")
	{
		pbac.GET(system, "versions", apiSysCtl.GetDetailVersions, cnt.AdminVersions.Name, true)
		pbac.GET(system, "scopes", apiSysCtl.GetScopes, cnt.SystemGetScopes.Name, false)
		pbac.GET(system, "configurations", apiSysCtl.GetSystemConfigurations, cnt.SystemGetSystemConfigurations.Name, true)
		logs := system.Group("logs")
		{
			pbac.GET(logs, "", apiSysCtl.ListLogs, cnt.SystemListLogs.Name, true)
			pbac.GET(logs, "download", apiSysCtl.DownloadLog, cnt.SystemDownloadLog.Name, true)
		}
	}
	flavorRGs := rg.Group("flavors")
	{
		pbac.GET(flavorRGs, "", apiAdminFlavorCtl.ListFlavors, cnt.AdminListFlavors.Name, true)
	}
	// flavor
	flavorRG := rg.Group("flavor")
	{
		pbac.POST(flavorRG, "", apiAdminFlavorCtl.CreateFlavor, cnt.AdminCreateFlavor.Name, true)
		flavorIdRG := flavorRG.Group(fmt.Sprintf(":%s", cnt.ParamFlavorID), mid.VerifyFlavor)
		{
			pbac.GET(flavorIdRG, "", apiAdminFlavorCtl.GetFlavor, cnt.AdminGetFlavor.Name, true)
			pbac.PUT(flavorIdRG, "", apiAdminFlavorCtl.UpdateFlavor, cnt.AdminUpdateFlavor.Name, true)
			pbac.DELETE(flavorIdRG, "", apiAdminFlavorCtl.DeleteFlavor, cnt.AdminDeleteFlavor.Name, true)
		}
	}

	// skeleton
	skeletonRGs := rg.Group("skeletons")
	{
		pbac.GET(skeletonRGs, "", apiAdminSkeletonCtl.ListSkeletons, cnt.AdminListSkeletons.Name, true)
	}
	skeletonRG := rg.Group("skeleton")
	{
		pbac.POST(skeletonRG, "", apiAdminSkeletonCtl.CreateSkeleton, cnt.AdminCreateSkeleton.Name, true)
		skeletonIdRG := skeletonRG.Group(fmt.Sprintf(":%s", cnt.ParamSkeletonID), mid.VerifySkeleton)
		{
			pbac.GET(skeletonIdRG, "", apiAdminSkeletonCtl.GetSkeleton, cnt.AdminGetSkeleton.Name, true)
			pbac.PUT(skeletonIdRG, "", apiAdminSkeletonCtl.UpdateSkeleton, cnt.AdminUpdateSkeleton.Name, true)
			pbac.DELETE(skeletonIdRG, "", apiAdminSkeletonCtl.DeleteSkeleton, cnt.AdminDeleteSkeleton.Name, true)
		}
	}

	// resource
	resourceRGs := rg.Group("resources")
	{
		pbac.GET(resourceRGs, "", apiAdminResourceCtl.ListResources, cnt.AdminListResources.Name, true)
	}
	resourceRG := rg.Group("resource")
	{
		pbac.POST(resourceRG, "", apiAdminResourceCtl.CreateResource, cnt.AdminCreateResource.Name, true)
		resourceIdRG := resourceRG.Group(fmt.Sprintf(":%s", cnt.ParamResourceID), mid.VerifyResource)
		{
			pbac.POST(resourceIdRG, "/sync", apiAdminResourceCtl.SyncResource, cnt.AdminSyncResource.Name, false)
			pbac.GET(resourceIdRG, "", apiAdminResourceCtl.GetResource, cnt.AdminGetResource.Name, true)
			pbac.PUT(resourceIdRG, "", apiAdminResourceCtl.UpdateResource, cnt.AdminUpdateResource.Name, true)
			pbac.DELETE(resourceIdRG, "", apiAdminResourceCtl.DeleteResource, cnt.AdminDeleteResource.Name, true)
		}
	}

	// task
	taskRGs := rg.Group("tasks")
	{
		pbac.GET(taskRGs, "", apiAdminTaskCtl.ListTasks, cnt.AdminListTasks.Name, true)
	}
	taskRG := rg.Group("task")
	{
		pbac.POST(taskRG, "", apiAdminTaskCtl.CreateTask, cnt.AdminCreateTask.Name, true)
		taskIdRG := taskRG.Group(fmt.Sprintf(":%s", cnt.ParamTaskID), mid.VerifyTask)
		{
			pbac.GET(taskIdRG, "", apiAdminTaskCtl.GetTask, cnt.AdminGetTask.Name, true)
			pbac.PUT(taskIdRG, "", apiAdminTaskCtl.UpdateTask, cnt.AdminGetTask.Name, true)
			pbac.DELETE(taskIdRG, "", apiAdminTaskCtl.DeleteTask, cnt.AdminDeleteTask.Name, true)
			resourceRG := taskIdRG.Group("resource")
			{
				resourceIdRG := resourceRG.Group(fmt.Sprintf(":%s", cnt.ParamResourceID), mid.VerifyResource)
				{
					pbac.DELETE(resourceIdRG, "", apiAdminTaskCtl.RemoveResourceFromTask, cnt.AdminRemoveResourceFromTask.Name, false)
				}
			}
			pbac.POST(taskIdRG, "/resources", apiAdminTaskCtl.AddResourcesToTask, cnt.AdminAddResourcesToTask.Name, false)

			// job endpoint
			pbac.GET(taskIdRG, "jobs", apiAdminJobCtl.ListJobsByTask, cnt.AdminListJobsByTask.Name, false)

			jobRG := taskIdRG.Group("job")
			{
				pbac.POST(jobRG, "", apiAdminJobCtl.CreateJobByTask, cnt.AdminCreateJobByTask.Name, false)
				jobIdRG := jobRG.Group(fmt.Sprintf(":%s", cnt.ParamJobID), mid.VerifyJobByTask)
				{
					pbac.GET(jobIdRG, "", apiAdminJobCtl.GetJobByTask, cnt.AdminGetJobByTask.Name, false)
					pbac.DELETE(jobIdRG, "", apiAdminJobCtl.DeleteJobByTask, cnt.AdminDeleteJobByTask.Name, false)
					pbac.POST(jobIdRG, "/terminate", apiAdminJobCtl.TerminateJobByTask, cnt.AdminTerminateJobByTask.Name, false)
					pbac.GET(jobIdRG, "logs", apiAdminLogCtl.ListLogs, cnt.AdminListLogs.Name, false)
					pbac.GET(jobIdRG, "log", apiAdminLogCtl.GetLog, cnt.AdminDownloadLog.Name, false)
				}
			}
		}
	}
}
