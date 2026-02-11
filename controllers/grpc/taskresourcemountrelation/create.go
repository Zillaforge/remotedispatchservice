package task

import (
	auth "RemoteDispatchService/authentication"
	authCom "RemoteDispatchService/authentication/common"
	cnt "RemoteDispatchService/constants"
	fsmRes "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
CreateTaskResourceMountRelation 呼叫 CreateTaskResourceMountRelation Storage Function 在 TaskResourceMountRelation 資料表中建立一筆資料，
將 Task 與 Resource 進行關聯，並指令掛載路徑。建立前確認 Task 與 Resource 的 Namespace 與 Provider 的是否一致且存在。

errors:
- 14000000(internal server error)
- 14010003(resource not found)
- 14040000(task not found)
- 14060000(namespace of task is not the same as resource)
- 14060001(provider of task is not the same as resource)
- 14060002(creator of task is not the same as resource)
*/
func (m *Method) CreateTaskResourceMountRelation(ctx context.Context, input *pb.TaskResourceMountRelationInfo) (output *pb.TaskResourceMountRelationInfo, err error) {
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

	// 取得 Resource 的 Namespace 與 Provider
	getResourceInput := &pb.GetResourceInput{
		ID: input.ResourceID,
	}
	getResourceOutput, getResourceErr := rds.GetResource(getResourceInput, ctx)
	if getResourceErr != nil {
		if e, ok := tkErr.IsError(getResourceErr); ok {
			switch e.Code() {
			case cCnt.GRPCResourceNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCResourceNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "rds.GetResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getResourceInput),
		).Error(getResourceErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	// 取得 Task 的 Namespace 與 Provider
	getTaskInput := &pb.GetTaskInput{
		ID: input.TaskID,
	}
	getTaskOutput, getTaskErr := rds.GetTask(getTaskInput, ctx)
	if getTaskErr != nil {
		if e, ok := tkErr.IsError(getTaskErr); ok {
			switch e.Code() {
			case cCnt.GRPCTaskNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCTaskNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "rds.GetTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getTaskInput),
		).Error(getTaskErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	// 檢查 Resource 與 Task 的 Namespace 是否一致
	if getResourceOutput.Namespace != getTaskOutput.Namespace {
		return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationNamespaceIsNotTheSameAsErr)
	}

	// 檢查 Resource 與 Task 的 Provider 是否一致
	if getResourceOutput.Provider != getTaskOutput.Provider {
		return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationProviderIsNotTheSameAsErr)
	}

	// 檢查 Resource 的狀態是否為finished
	if getResourceOutput.Status != fsmRes.FinishedState {
		return nil, tkErr.New(cCnt.GRPCResourceIsNotReadyErr, input.ResourceID)
	}

	// 檢查 Resource 與 Task 的 建立者是否一致
	if getResourceOutput.UserID != getTaskOutput.UserID {
		// Task 建立者若為 Tenant Admin/Tenant Owner 皆可以使用專案下成員的 Resources
		getMembershipInput := &authCom.GetMembershipInput{
			UserId:    getTaskOutput.UserID,
			ProjectId: getTaskOutput.ProjectID,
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

	// 建立 Task Resource Mount Relation
	createTaskResourceMountRelationInput := &common.CreateTaskResourceMountRelationInput{
		TaskResourceMountRelation: tables.TaskResourceMountRelation{
			ID:         input.ID,
			ResourceID: input.ResourceID,
			TaskID:     input.TaskID,
			MountPath:  input.MountPath,
		},
	}
	createTaskResourceMountRelationOutput, createTaskResourceMountRelationErr := storages.Use().CreateTaskResourceMountRelation(ctx, createTaskResourceMountRelationInput)
	if createTaskResourceMountRelationErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CreateTaskResourceMountRelation(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createTaskResourceMountRelationInput),
		).Error(createTaskResourceMountRelationErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.storage2pb(&createTaskResourceMountRelationOutput.TaskResourceMountRelation), nil
}
