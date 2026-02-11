package common

import (
	auth "RemoteDispatchService/authentication"
	authCom "RemoteDispatchService/authentication/common"
	cnt "RemoteDispatchService/constants"
	"context"
	"fmt"

	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
)

type Task struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Command          string   `json:"command"`
	Description      string   `json:"description"`
	Environments     []string `json:"environments"`
	FlavorID         string   `json:"flavorId"`
	Namespace        string   `json:"namespace"`
	OutputMountPaths []string `json:"outputMountPaths"`
	Provider         string   `json:"provider"`
	ProjectID        string   `json:"projectId"`
	SkeletonID       string   `json:"skeletonId"`
	User             User     `json:"user"`
	Webhook          string   `json:"webhook"`
	CreatedAt        string   `json:"createdAt"`
	UpdatedAt        string   `json:"updatedAt"`
	Status           string   `json:"status"`
	Count            int      `json:"count"`
	_                struct{}
}

type TaskInterface interface {
	ExtractByProto(ctx context.Context, proto *pb.TaskInfo)
}

func (r *Task) ExtractByProto(ctx context.Context, proto *pb.TaskInfo) {
	if proto == nil {
		return
	}
	r.ID = proto.ID
	r.Name = proto.Name
	r.Command = proto.Command
	r.Description = proto.Description
	r.Environments = proto.Environments
	r.FlavorID = proto.FlavorID
	r.Namespace = proto.Namespace
	r.OutputMountPaths = proto.OutputMountPaths
	r.Provider = proto.Provider
	r.ProjectID = proto.ProjectID
	r.SkeletonID = proto.SkeletonID
	r.Webhook = proto.Webhook
	r.CreatedAt = proto.CreatedAt
	r.UpdatedAt = proto.UpdatedAt

	// 用 UserID 換 User 資訊
	getUserInput := &authCom.GetUserInput{
		ID:        proto.UserID,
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
		fmt.Sprintf("%s=%s", cnt.DBWhereTaskID, proto.ID),
		fmt.Sprintf("%s=%s", cnt.DBWhereIsDeleted, "false"),
	)
	listJobsOutput, listJobsErr := rds.ListJobs(listJobsInput, ctx)
	if listJobsErr == nil {
		r.Count = len(listJobsOutput.Data)
		if r.Count != 0 {
			r.Status = listJobsOutput.Data[0].Status
		} else {
			r.Status = "ready"
		}
	}
}
