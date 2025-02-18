package task

import (
	auth "RemoteDispatchService/authentication"
	authCom "RemoteDispatchService/authentication/common"
	cnt "RemoteDispatchService/constants"
	fsmRes "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
AddResourcesToTask 驗證 task 是否存在，並且確認 TaskResourceMountRelationInfo 參數，
系統會依序驗證每個 Resource 是否與欲建立的 Task 在相同的 Namespace、Provider 以及 Creator。

errors:
- 14000000(internal server error)
- 14010003(resource not found)
- 14010009(resource is not ready)
- 14060000(namespace of task is not the same as resource)
- 14060001(provider of task is not the same as resource)
- 14060002(creator of task is not the same as resource)
- 14060003(duplicate resource %s detected)
- 14060004(directory %s is already mounted)
*/

func (m *Method) AddResourcesToTask(ctx context.Context, input *pb.AddResourcesToTaskInput) (output *emptypb.Empty, err error) {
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

	// get task info
	getTaskInput := &pb.GetTaskInput{
		ID: input.TaskID,
	}
	getTaskOutput, getTaskErr := rds.GetTaskDetail(getTaskInput, ctx)
	if getTaskErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.GetTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getTaskInput),
		).Error(getTaskErr.Error())
		return nil, getTaskErr
	}

	// 以 map 方式建立 Task 已經擁有的 Resources 與 MountPaths
	resourceIsUsed := make(map[string]bool)
	mountPathIsUsed := make(map[string]bool)
	for _, relationsInDB := range getTaskOutput.TaskResourceDetailInfos {
		resourceIsUsed[relationsInDB.TaskResourceMountRelationInfo.ResourceID] = true
		if relationsInDB.TaskResourceMountRelationInfo.MountPath != nil {
			mountPathIsUsed[*relationsInDB.TaskResourceMountRelationInfo.MountPath] = true
		}
	}

	for _, relation := range input.TaskResourceMountRelationInfo {
		if resourceIsUsed[relation.ResourceID] {
			return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationDuplicateResourceDetectedErr, relation.ResourceID)
		}
		if relation.MountPath != nil && mountPathIsUsed[*relation.MountPath] {
			return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationDirectoryIsAlreadyMountedErr, *relation.MountPath)
		}

		getResourceInput := &pb.GetResourceInput{
			ID: relation.ResourceID,
		}
		getResourceOutput, getResourceErr := rds.GetResource(getResourceInput, ctx)
		if getResourceErr != nil {
			return nil, getResourceErr
		}
		if getResourceOutput.Status != fsmRes.FinishedState {
			return nil, tkErr.New(cCnt.GRPCResourceIsNotReadyErr, relation.ResourceID)
		}
		if getResourceOutput.Namespace != getTaskOutput.TaskInfo.Namespace {
			return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationNamespaceIsNotTheSameAsErr)
		}
		if getResourceOutput.Provider != getTaskOutput.TaskInfo.Provider {
			return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationProviderIsNotTheSameAsErr)
		}
		if getResourceOutput.UserID != getTaskOutput.TaskInfo.UserID {
			// Task 建立者若為 Tenant Admin/Tenant Owner 皆可以使用專案下成員的 Resources
			getMembershipInput := &authCom.GetMembershipInput{
				UserId:    getTaskOutput.TaskInfo.UserID,
				ProjectId: getTaskOutput.TaskInfo.ProjectID,
			}
			getMembershipOutput, getMembershipErr := auth.Use().GetMembership(ctx, getMembershipInput)
			if getMembershipErr != nil {
				zap.L().With(
					zap.String(cnt.GRPC, "auth.Use().GetMembership(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", getMembershipInput),
				).Error(getMembershipErr.Error())
				return nil, tkErr.New(cCnt.GRPCInternalServerErr)
			}
			if getMembershipOutput.TenantRole == cnt.TenantMember.String() {
				return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationCreatorIsNotTheSameAsErr)
			}
		}
	}

	// create the task resource mount relation
	for _, mountPath := range input.TaskResourceMountRelationInfo {
		createTaskResourceMountRelationInput := &pb.TaskResourceMountRelationInfo{
			ResourceID: mountPath.ResourceID,
			TaskID:     input.TaskID,
			MountPath:  mountPath.MountPath,
		}
		if _, createTaskResourceMountRelationErr := rds.CreateTaskResourceMountRelation(createTaskResourceMountRelationInput, ctx); createTaskResourceMountRelationErr != nil {
			zap.L().With(
				zap.String(cnt.Controller, "rds.CreateTaskResourceMountRelation(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", createTaskResourceMountRelationInput),
			).Error(createTaskResourceMountRelationErr.Error())
			return nil, createTaskResourceMountRelationErr
		}
	}

	return &emptypb.Empty{}, nil
}
