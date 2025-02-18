package common

import (
	auth "RemoteDispatchService/authentication"
	authCom "RemoteDispatchService/authentication/common"
	cnt "RemoteDispatchService/constants"
	"context"
	"fmt"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
)

type TaskDetail struct {
	ID               string               `json:"id"`
	Name             string               `json:"name"`
	Command          string               `json:"command"`
	Description      string               `json:"description"`
	Environments     []string             `json:"environments"`
	Flavor           Flavor               `json:"flavor"`
	Namespace        string               `json:"namespace"`
	OutputMountPaths []string             `json:"outputMountPaths"`
	Provider         string               `json:"provider"`
	ProjectID        string               `json:"projectId"`
	Skeleton         Skeleton             `json:"skeleton"`
	User             User                 `json:"user"`
	Webhook          string               `json:"webhook"`
	CreatedAt        string               `json:"createdAt"`
	UpdatedAt        string               `json:"updatedAt"`
	Resources        []TaskResourceDetail `json:"resources"`
	Status           string               `json:"status"`
	_                struct{}
}

type TaskDetailInterface interface {
	ExtractByProto(ctx context.Context, proto *pb.TaskDetailInfo)
}

func (r *TaskDetail) ExtractByProto(ctx context.Context, proto *pb.TaskDetailInfo) {
	if proto == nil {
		return
	}
	r.ID = proto.TaskInfo.ID
	r.Name = proto.TaskInfo.Name
	r.Command = proto.TaskInfo.Command
	r.Description = proto.TaskInfo.Description
	r.Environments = proto.TaskInfo.Environments
	r.Namespace = proto.TaskInfo.Namespace
	r.OutputMountPaths = proto.TaskInfo.OutputMountPaths
	r.Provider = proto.TaskInfo.Provider
	r.ProjectID = proto.TaskInfo.ProjectID
	r.Webhook = proto.TaskInfo.Webhook
	r.CreatedAt = proto.TaskInfo.CreatedAt
	r.UpdatedAt = proto.TaskInfo.UpdatedAt
	r.Flavor.ExtractByProto(proto.FlavorInfo)
	r.Skeleton.ExtractByProto(proto.SkeletonInfo)

	// 用 UserID 換 User 資訊
	getUserInput := &authCom.GetUserInput{
		ID:        proto.TaskInfo.UserID,
		Cacheable: false,
	}
	getUserOutput, getUserErr := auth.Use().GetUser(ctx, getUserInput)
	if getUserErr == nil {
		r.User = User{
			ID:          getUserOutput.ID,
			Account:     getUserOutput.Account,
			DisplayName: getUserOutput.DisplayName,
		}
	}

	// 計算 Task 底下有多少的 Jobs 與取得最新 Job 的狀態
	listJobsInput := &pb.ListInput{}
	listJobsInput.Where = append(listJobsInput.Where,
		fmt.Sprintf("%s=%s", cnt.DBWhereTaskID, proto.TaskInfo.ID),
	)
	listJobsOutput, listJobsErr := rds.ListJobs(listJobsInput, ctx)
	if listJobsErr == nil {
		if len(listJobsOutput.Data) != 0 {
			r.Status = listJobsOutput.Data[0].Status
		} else {
			r.Status = "ready"
		}
	}

	// 取得 Task 底下包含哪些 Resource
	r.Resources = make([]TaskResourceDetail, len(proto.TaskResourceDetailInfos))
	for i, resource := range proto.TaskResourceDetailInfos {
		r.Resources[i].ExtractByProto(resource)
	}
}
