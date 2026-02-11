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
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"

	"go.uber.org/zap"
	"golang.org/x/exp/slices"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
CreateTask 驗證 Namespace 與 Provider 是否存在 Allowed 名單內，
並且確認 Skeleton ID 與 Flavor ID 是否存在。若有帶入 TaskResourceMountRelationInfo 參數，
系統會依序驗證每個 Resource 是否與欲建立的 Task 在相同的 Namespace 與 Provider。

errors:
- 14000000(internal server error)
- 14010003(resource not found)
- 14010009(resource is not ready)
- 14020000(flavor not found)
- 14030000(skeleton not found)
- 14040001(task's Namespace is invalid)
- 14040002(task's Provider is invalid)
- 14060000(namespace of task is not the same as resource)
- 14060001(provider of task is not the same as resource)
- 14100000(project not found)
- 14060002(creator of task is not the same as resource)
- 14060003(duplicate resource %s detected)
- 14060004(directory %s is already mounted)
*/
func (m *Method) CreateTask(ctx context.Context, input *pb.TaskInfo) (output *pb.TaskInfo, err error) {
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

	// 檢查 input.Project 是否存在 IAM
	getProjectInput := &authCom.GetProjectInput{
		ID: input.ProjectID,
	}
	if _, getProjectErr := auth.Use().GetProject(ctx, getProjectInput); getProjectErr != nil {
		if e, ok := tkErr.IsError(getProjectErr); ok {
			switch e.Code() {
			case cnt.AuthProjectNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCProjectNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "auth.Use().GetProject(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getProjectInput),
		).Error(getProjectErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	// 檢查 Namespace
	allowNS := mviper.GetStringSlice("RemoteDispatchService.scopes.allow_namespaces")
	if len(allowNS) > 0 {
		if !slices.Contains(allowNS, input.Namespace) {
			zap.L().With(
				zap.String(cnt.GRPC, "if !slices.Contains(allowNS, input.Namespace) ..."),
				zap.String(cnt.RequestID, requestID),
				zap.Any("namespace", input.Namespace),
			).Error(err.Error())
			return nil, tkErr.New(cCnt.GRPCTaskNamespaceInvalidErr)
		}
	}

	// check the provider is allow
	allowPS := mviper.GetStringSlice("RemoteDispatchService.scopes.allow_providers")
	if len(allowPS) > 0 {
		if !slices.Contains(allowPS, input.Provider) {
			err = tkErr.New(cCnt.GRPCTaskProviderInvalidErr)
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
				zap.Any("provider", input.Provider),
			).Error(err.Error())
			return
		}
	}

	// 檢查 Provider 是否有在指定的 namespace 中
	allowProvider := mviper.GetStringSlice(fmt.Sprintf("dispatch.provider_rules.%s", input.Namespace))
	if !slices.Contains(allowProvider, input.Provider) {
		zap.L().With(
			zap.String(cnt.GRPC, "if !slices.Contains(allowProvider, input.Provider) ..."),
			zap.String(cnt.RequestID, requestID),
			zap.Any("allow Provider", allowProvider),
			zap.String("provider", input.Provider),
		).Error(cCnt.GRPCTaskProviderInvalidErrMsg)
		return nil, tkErr.New(cCnt.GRPCTaskProviderInvalidErr)
	}

	// 檢查output_mount_paths 必須都是絕對路徑
	for _, path := range input.OutputMountPaths {
		if !filepath.IsAbs(path) {
			err = tkErr.New(cCnt.GRPCTaskOutputMountPathsNeedAbsolutePathErr)
			zap.L().With(
				zap.String(cnt.GRPC, "check output_mount_paths is abs"),
				zap.String(cnt.RequestID, requestID),
				zap.String("path", path),
			).Error(err.Error())
			return
		}
	}

	// OutputMountPaths 由 []string 轉 []byte
	bytesOutputMountPaths, marshalErr := json.Marshal(input.OutputMountPaths)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input.OutputMountPaths),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr).WithInner(marshalErr)
	}

	// Environments 由 []string 轉 []byte
	input.Environments = append(input.Environments, "SLURM_GET_USER_ENV=1")
	bytesEnvironments, marshalErr := json.Marshal(input.Environments)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input.OutputMountPaths),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr).WithInner(marshalErr)
	}

	// 檢查 Skeleton 是否存在
	getSkeletonInput := &pb.GetSkeletonInput{
		ID: input.SkeletonID,
	}
	getSkeletonOutput, getSkeletonErr := rds.GetSkeleton(getSkeletonInput, ctx)
	if getSkeletonErr != nil {
		if e, ok := tkErr.IsError(getSkeletonErr); ok {
			switch e.Code() {
			case cCnt.GRPCSkeletonNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCSkeletonNotFoundErr)
			}
			zap.L().With(
				zap.String(cnt.GRPC, "rds.GetSkeleton(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getSkeletonInput),
			).Error(getSkeletonErr.Error())
			return nil, tkErr.New(cCnt.GRPCInternalServerErr)
		}
	}

	// 檢查 Flavor 是否存在
	getFlavorInput := &pb.GetFlavorInput{
		ID: input.FlavorID,
	}
	if _, getFlavorErr := rds.GetFlavor(getFlavorInput, ctx); getFlavorErr != nil {
		if e, ok := tkErr.IsError(getFlavorErr); ok {
			switch e.Code() {
			case cCnt.GRPCFlavorNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCFlavorNotFoundErr)
			}
			zap.L().With(
				zap.String(cnt.GRPC, "rds.GetFlavor(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getFlavorInput),
			).Error(getFlavorErr.Error())
			return nil, tkErr.New(cCnt.GRPCInternalServerErr)
		}
	}

	// 若有 TaskResourceMountRelationInfo 則確認每一個 Resource 狀態皆為 finished
	// 否則返回錯誤訊息
	imageTypeResource := false
	if input.TaskResourceMountRelationInfo != nil && len(input.TaskResourceMountRelationInfo) != 0 {
		for _, relation := range input.TaskResourceMountRelationInfo {
			getResourceInput := &pb.GetResourceInput{
				ID: relation.ResourceID,
			}
			getResourceOutput, getResourceErr := rds.GetResource(getResourceInput, ctx)
			if getResourceErr != nil {
				if e, ok := tkErr.IsError(getResourceErr); ok {
					switch e.Code() {
					case cCnt.GRPCResourceNotFoundErrCode:
						return nil, tkErr.New(cCnt.GRPCResourceNotFoundErr)
					}
					zap.L().With(
						zap.String(cnt.GRPC, "rds.GetResource(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", getResourceInput),
					).Error(getResourceErr.Error())
					return nil, tkErr.New(cCnt.GRPCInternalServerErr)
				}
			}
			if getResourceOutput.Status != fsmRes.FinishedState {
				return nil, tkErr.New(cCnt.GRPCResourceIsNotReadyErr, relation.ResourceID)
			}
			if getResourceOutput.Namespace != input.Namespace {
				return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationNamespaceIsNotTheSameAsErr)
			}
			if getResourceOutput.Provider != input.Provider {
				return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationProviderIsNotTheSameAsErr)
			}
			if getResourceOutput.Type == cnt.ResourceTypeImage {
				imageTypeResource = true
			}
			if getResourceOutput.UserID != input.UserID {
				// Tenant Admin/Tenant Owner 皆可以使用專案下成員的 Resources
				getMembershipInput := &authCom.GetMembershipInput{
					UserId:    input.UserID,
					ProjectId: input.ProjectID,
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
	}
	// all resource no image type
	if !imageTypeResource {
		return nil, tkErr.New(cCnt.GRPCTaskMissingImageTypeResourceErr)
	}

	// if skeleton type is nextflow verify nf scripts
	if getSkeletonOutput.Type == cnt.SkeletonTypeNextflow {
		scriptsPath, err := url.Parse(input.Command)
		if err != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "url.Parse(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("ns scripts path", input.Command),
			).Error(err.Error())
			return nil, tkErr.New(cCnt.GRPCInternalServerErr)
		}
		allowScheme := mviper.GetStringSlice(fmt.Sprintf("dispatch.migrator_rules.%s.input", input.Namespace))
		if !slices.Contains(allowScheme, scriptsPath.Scheme) {
			err = tkErr.New(cCnt.GRPCResourceSchemeInvalidErr)
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
				zap.Any("allow scheme", allowScheme),
				zap.String("scheme", scriptsPath.Scheme),
			).Error(err.Error())
			return nil, err
		}
		// ex: des://project-id/path
		input.Command = fmt.Sprintf("%s://%s", scriptsPath.Scheme, filepath.Join(input.ProjectID, scriptsPath.Host, scriptsPath.Path))
	}

	// 以 map 方式建立 Task 已經擁有的 Resources 與 MountPaths
	resourceIsUsed := make(map[string]bool)
	mountPathIsUsed := make(map[string]bool)
	// 若有重複的 Resource 或 MountPath 則回傳錯誤
	for _, mountPath := range input.TaskResourceMountRelationInfo {
		if resourceIsUsed[mountPath.ResourceID] {
			return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationDuplicateResourceDetectedErr, mountPath.ResourceID)
		} else {
			resourceIsUsed[mountPath.ResourceID] = true
		}
		if mountPath.MountPath != nil {
			if mountPathIsUsed[*mountPath.MountPath] {
				return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationDirectoryIsAlreadyMountedErr, *mountPath.MountPath)
			} else {
				mountPathIsUsed[*mountPath.MountPath] = true
			}
		}
	}

	// 建立 Task
	createTaskInput := &common.CreateTaskInput{
		Task: tables.Task{
			Name:             input.Name,
			Command:          input.Command,
			Description:      input.Description,
			Environments:     bytesEnvironments,
			FlavorID:         input.FlavorID,
			Namespace:        input.Namespace,
			OutputMountPaths: bytesOutputMountPaths,
			Provider:         input.Provider,
			ProjectID:        input.ProjectID,
			SkeletonID:       input.SkeletonID,
			UserID:           input.UserID,
			Webhook:          input.Webhook,
		},
	}
	createTaskOutput, createTaskErr := storages.Use().CreateTask(ctx, createTaskInput)
	if createTaskErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CreateTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createTaskInput),
		).Error(createTaskErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	// 建立 Task Resource Mount Relation
	for _, mountPath := range input.TaskResourceMountRelationInfo {
		createTaskResourceMountRelationInput := &pb.TaskResourceMountRelationInfo{
			ResourceID: mountPath.ResourceID,
			TaskID:     createTaskOutput.Task.ID,
			MountPath:  mountPath.MountPath,
		}
		if _, createTaskResourceMountRelationErr := rds.CreateTaskResourceMountRelation(createTaskResourceMountRelationInput, ctx); createTaskResourceMountRelationErr != nil {
			if e, ok := tkErr.IsError(createTaskResourceMountRelationErr); ok {
				switch e.Code() {
				case cCnt.GRPCResourceNotFoundErrCode:
					return nil, tkErr.New(cCnt.GRPCResourceNotFoundErr)
				case cCnt.GRPCTaskNotFoundErrCode:
					return nil, tkErr.New(cCnt.GRPCTaskNotFoundErr)
				case cCnt.GRPCTaskResourceMountRelationNamespaceIsNotTheSameAsErrCode:
					return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationNamespaceIsNotTheSameAsErr)
				case cCnt.GRPCTaskResourceMountRelationProviderIsNotTheSameAsErrCode:
					return nil, tkErr.New(cCnt.GRPCTaskResourceMountRelationProviderIsNotTheSameAsErr)
				}
			}
			zap.L().With(
				zap.String(cnt.Controller, "rds.CreateTaskResourceMountRelation(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", createTaskResourceMountRelationInput),
			).Error(createTaskResourceMountRelationErr.Error())
			return nil, tkErr.New(cCnt.GRPCInternalServerErr)
		}
	}

	return m.storage2pb(&createTaskOutput.Task), nil
}
