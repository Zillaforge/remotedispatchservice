package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"
	"time"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
GetTaskDetail 回傳指定 ID 的 Task 資訊，包含相關聯的 Skeleton, Flavor 與 TaskResourceMountRelations

errors:
- 14000000(internal server error)
- 14040000(task not found)
*/
func (m *Method) GetTaskDetail(ctx context.Context, input *pb.GetTaskInput) (output *pb.TaskDetailInfo, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":  &input,
			"output": &output,
			"error":  &err,
		},
	)

	getTaskDetailInput := &common.GetTaskInput{
		ID: input.ID,
	}
	getTaskDetailOutput, getTaskDetailErr := storages.Use().GetTaskDetail(ctx, getTaskDetailInput)
	if getTaskDetailErr != nil {
		if e, ok := tkErr.IsError(getTaskDetailErr); ok {
			switch e.Code() {
			case cnt.StorageTaskNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCTaskNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().GetTaskDetail(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getTaskDetailInput),
		).Error(getTaskDetailErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	output = &pb.TaskDetailInfo{
		TaskInfo: m.storage2pb(&getTaskDetailOutput.Task),
		FlavorInfo: &pb.FlavorInfo{
			ID:        getTaskDetailOutput.Task.FlavorID,
			Name:      getTaskDetailOutput.Task.Flavor.Name,
			MetaData:  getTaskDetailOutput.Task.Flavor.MetaData,
			CreatedAt: getTaskDetailOutput.Task.Flavor.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt: getTaskDetailOutput.Task.Flavor.UpdatedAt.UTC().Format(time.RFC3339),
		},
		SkeletonInfo: &pb.SkeletonInfo{
			ID:          getTaskDetailOutput.Task.SkeletonID,
			Name:        getTaskDetailOutput.Task.Skeleton.Name,
			Description: getTaskDetailOutput.Task.Skeleton.Description,
			Type:        getTaskDetailOutput.Task.Skeleton.Type,
			Source:      getTaskDetailOutput.Task.Skeleton.Source,
			Enable:      getTaskDetailOutput.Task.Skeleton.Enable,
			CreatedAt:   getTaskDetailOutput.Task.Skeleton.CreatedAt.UTC().Format(time.RFC3339),
			UpdatedAt:   getTaskDetailOutput.Task.Skeleton.UpdatedAt.UTC().Format(time.RFC3339),
		},
	}

	for _, d := range getTaskDetailOutput.Task.TaskResourceMountRelations {
		taskResourceDetailInfo := &pb.TaskResourceDetailInfo{
			TaskResourceMountRelationInfo: &pb.TaskResourceMountRelationInfo{
				ID:         d.ID,
				ResourceID: d.ResourceID,
				TaskID:     d.TaskID,
				MountPath: func(t *string) *string {
					if t != nil {
						return d.MountPath
					}
					return nil
				}(d.MountPath),
			},
			ResourceInfo: &pb.ResourceInfo{
				ID:          d.Resource.ID,
				Name:        d.Resource.Name,
				Description: d.Resource.Description,
				Extra:       d.Resource.Extra,
				Namespace:   d.Resource.Namespace,
				ProjectID:   d.Resource.ProjectID,
				Provider:    d.Resource.Provider,
				Status:      d.Resource.Status,
				Type:        d.Resource.Type,
				URI:         d.Resource.URI,
				UserID:      d.Resource.UserID,
				LastSyncAt: func(t *time.Time) *string {
					if t != nil {
						formatTime := (*t).UTC().Format(time.RFC3339)
						return &formatTime
					}
					return nil
				}(d.Resource.LastSyncAt),
				ExpiredAt: func(t *time.Time) *string {
					if t != nil {
						formatTime := (*t).UTC().Format(time.RFC3339)
						return &formatTime
					}
					return nil
				}(d.Resource.ExpiredAt),
				CreatedAt: d.Resource.CreatedAt.UTC().Format(time.RFC3339),
				UpdatedAt: d.Resource.UpdatedAt.UTC().Format(time.RFC3339),
			},
		}
		output.TaskResourceDetailInfos = append(output.TaskResourceDetailInfos, taskResourceDetailInfo)
	}
	return output, nil
}
