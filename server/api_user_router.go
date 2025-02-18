package server

import (
	cnt "RemoteDispatchService/constants"
	apiSysCtl "RemoteDispatchService/controllers/api/system"
	apiUserFlavorCtl "RemoteDispatchService/controllers/api/user/flavor"
	apiUserJobCtl "RemoteDispatchService/controllers/api/user/job"
	apiUserLogCtl "RemoteDispatchService/controllers/api/user/log"
	apiUserResourceCtl "RemoteDispatchService/controllers/api/user/resource"
	apiUserSkeletonCtl "RemoteDispatchService/controllers/api/user/skeleton"
	apiUserTaskCtl "RemoteDispatchService/controllers/api/user/task"
	mid "RemoteDispatchService/middlewares/api"
	"fmt"

	"github.com/gin-gonic/gin"
	pbac "pegasus-cloud.com/aes/toolkits/pbac/gin"
)

func enableUserRemoteDispatchServiceRouter(rg *gin.RouterGroup) {
	pbac.GET(rg, "version", apiSysCtl.GetPlainTextVersion, cnt.UserVersion.Name, false)
	pbac.GET(rg, "scopes", apiSysCtl.GetScopes, cnt.SystemGetScopes.Name, false)
	rg.Use(mid.VerifyUserToken)
	rg.Use(mid.VerifyNamespace)

	flavorRGs := rg.Group("flavors")
	{
		pbac.GET(flavorRGs, "", apiUserFlavorCtl.ListFlavors, cnt.UserListFlavors.Name, true)
	}

	flavorRG := rg.Group("flavor")
	{
		flavorIdRG := flavorRG.Group(fmt.Sprintf(":%s", cnt.ParamFlavorID), mid.VerifyFlavor)
		{
			pbac.GET(flavorIdRG, "", apiUserFlavorCtl.GetFlavor, cnt.UserGetFlavor.Name, true)
		}
	}

	skeletonRGs := rg.Group("skeletons")
	{
		pbac.GET(skeletonRGs, "", apiUserSkeletonCtl.ListSkeletons, cnt.UserListSkeletons.Name, true)
	}

	skeletonRG := rg.Group("skeleton")
	{
		skeletonIdRG := skeletonRG.Group(fmt.Sprintf(":%s", cnt.ParamSkeletonID), mid.VerifySkeleton)
		{
			pbac.GET(skeletonIdRG, "", apiUserSkeletonCtl.GetSkeleton, cnt.UserGetSkeleton.Name, true)
		}
	}

	projRG := rg.Group(fmt.Sprintf("project/:%s", cnt.ParamProjectID), mid.VerifyMembership)
	{
		pbac.GET(projRG, "resources", apiUserResourceCtl.ListResources, cnt.UserListResources.Name, false)
		resourceRG := projRG.Group("resource")
		{
			pbac.POST(resourceRG, "", apiUserResourceCtl.CreateResource, cnt.UserCreateResource.Name, false)
			resourceIdRG := resourceRG.Group(fmt.Sprintf(":%s", cnt.ParamResourceID), mid.VerifyResource)
			{
				pbac.POST(resourceIdRG, "/sync", apiUserResourceCtl.SyncResource, cnt.UserSyncResource.Name, false)
				pbac.GET(resourceIdRG, "", apiUserResourceCtl.GetResource, cnt.UserGetResource.Name, false)
				pbac.PUT(resourceIdRG, "", apiUserResourceCtl.UpdateResource, cnt.UserUpdateResource.Name, false)
				pbac.DELETE(resourceIdRG, "", apiUserResourceCtl.DeleteResource, cnt.UserDeleteResource.Name, false)
			}
		}
		pbac.GET(projRG, "tasks", apiUserTaskCtl.ListTasks, cnt.UserListTasks.Name, false)
		taskRG := projRG.Group("task")
		{
			pbac.POST(taskRG, "", apiUserTaskCtl.CreateTask, cnt.UserCreateTask.Name, false)
			taskIdRG := taskRG.Group(fmt.Sprintf(":%s", cnt.ParamTaskID), mid.VerifyTask)
			{
				pbac.GET(taskIdRG, "", apiUserTaskCtl.GetTask, cnt.UserGetTask.Name, false)
				pbac.PUT(taskIdRG, "", apiUserTaskCtl.UpdateTask, cnt.UserUpdateTask.Name, false)
				pbac.DELETE(taskIdRG, "", apiUserTaskCtl.DeleteTask, cnt.UserDeleteTask.Name, false)
				resourceRG := taskIdRG.Group("resource")
				{
					resourceIdRG := resourceRG.Group(fmt.Sprintf(":%s", cnt.ParamResourceID), mid.VerifyResource)
					{
						pbac.DELETE(resourceIdRG, "", apiUserTaskCtl.RemoveResourceFromTask, cnt.UserRemoveResourceFromTask.Name, false)
					}
				}
				pbac.POST(taskIdRG, "/resources", apiUserTaskCtl.AddResourcesToTask, cnt.UserAddResourcesToTask.Name, false)

				// job endpoint
				pbac.GET(taskIdRG, "jobs", apiUserJobCtl.ListJobsByTask, cnt.UserListJobsByTask.Name, false)

				jobRG := taskIdRG.Group("job")
				{
					pbac.POST(jobRG, "", apiUserJobCtl.CreateJobByTask, cnt.UserCreateJobByTask.Name, false)
					jobIdRG := jobRG.Group(fmt.Sprintf(":%s", cnt.ParamJobID), mid.VerifyJobByTask)
					{
						pbac.GET(jobIdRG, "", apiUserJobCtl.GetJobByTask, cnt.UserGetJobByTask.Name, false)
						pbac.DELETE(jobIdRG, "", apiUserJobCtl.DeleteJobByTask, cnt.UserDeleteJobByTask.Name, false)
						pbac.POST(jobIdRG, "/terminate", apiUserJobCtl.TerminateJobByTask, cnt.UserTerminateJobByTask.Name, false)
						pbac.GET(jobIdRG, "logs", apiUserLogCtl.ListLogs, cnt.UserListLogs.Name, false)
						pbac.GET(jobIdRG, "log", apiUserLogCtl.GetLog, cnt.UserGetLog.Name, false)
					}
				}
			}
		}
	}
}
