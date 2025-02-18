package resource

import (
	auth "RemoteDispatchService/authentication"
	authCom "RemoteDispatchService/authentication/common"
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
	resMod "RemoteDispatchService/modules/resource"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"go.uber.org/zap"
	"golang.org/x/exp/slices"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
CreateResource 在資料庫建立 Resource 之前，驗證 Namespace, Resource Type, Scheme 與 Provider 的合法性。

errors:
- 14000000(internal server error)
- 14010001(resource's Namespace is invalid)
- 14010002(resource's Type is invalid)
- 14010005(resource scheme is invalid)
- 14010006(resource provider is invalid)
- 14100000(project not found)
*/
func (m *Method) CreateResource(ctx context.Context, input *pb.ResourceInfo) (output *pb.ResourceInfo, err error) {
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

	output = &pb.ResourceInfo{}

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

	// check the namespace is allow
	allowNS := mviper.GetStringSlice("RemoteDispatchService.scopes.allow_namespaces")
	if len(allowNS) > 0 {
		if !slices.Contains(allowNS, input.Namespace) {
			err = tkErr.New(cCnt.GRPCResourceNamespaceInvalidErr)
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
				zap.Any("namespace", input.Namespace),
			).Error(err.Error())
			return
		}
	}

	// check the provider is allow
	allowPS := mviper.GetStringSlice("RemoteDispatchService.scopes.allow_providers")
	if len(allowPS) > 0 {
		if !slices.Contains(allowPS, input.Provider) {
			err = tkErr.New(cCnt.GRPCResourceProviderInvalidErr)
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
				zap.Any("provider", input.Provider),
			).Error(err.Error())
			return
		}
	}

	// check the resource type is allow
	if !slices.Contains(cnt.ResourceTypes, input.Type) {
		err = tkErr.New(cCnt.GRPCResourceTypeInvalidErr)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("type", input.Type),
		).Error(err.Error())
		return
	}

	// if the resource type is image check the schema
	if input.Type == cnt.ResourceTypeImage && input.Scheme != "crm" {
		err = tkErr.New(cCnt.GRPCResourceSchemeInvalidErr)
		zap.L().With(
			zap.String(cnt.Controller, "image type resource scheme invalid"),
			zap.String(cnt.RequestID, requestID),
			zap.String("resource type", input.Type),
			zap.String("input scheme ", input.Scheme),
		).Error(err.Error())
		return
	}

	// check the input schema exist in migrator_rules namespace's input
	allowScheme := mviper.GetStringSlice(fmt.Sprintf("dispatch.migrator_rules.%s.input", input.Namespace))
	if !slices.Contains(allowScheme, input.Scheme) {
		err = tkErr.New(cCnt.GRPCResourceSchemeInvalidErr)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("allow scheme", allowScheme),
			zap.String("scheme", input.Scheme),
		).Error(err.Error())
		return
	}

	// check the provider exist in provider_rules namespace
	allowProvider := mviper.GetStringSlice(fmt.Sprintf("dispatch.provider_rules.%s", input.Namespace))
	if !slices.Contains(allowProvider, input.Provider) {
		err = tkErr.New(cCnt.GRPCResourceProviderInvalidErr)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.Any("allow Provider", allowProvider),
			zap.String("scheme", input.Provider),
		).Error(err.Error())
		return
	}

	uri := url.URL{
		Scheme: input.Scheme,
		Host:   input.ProjectID,
		Path:   input.URI,
	}
	resourceExtra := &resMod.Extra{
		Capacity: &resMod.Capacity{},
	}
	byteResourceExtra, marshalErr := json.Marshal(resourceExtra)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Task, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", resourceExtra),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr).WithInner(marshalErr)
	}

	createInput := &common.CreateResourceInput{
		Resource: tables.Resource{
			ID:          input.ID,
			Name:        input.Name,
			Description: input.Description,
			Extra:       byteResourceExtra,
			Namespace:   input.Namespace,
			ProjectID:   input.ProjectID,
			Provider:    input.Provider,
			Status:      input.Status,
			Type:        input.Type,
			URI:         uri.String(),
			UserID:      input.UserID,
			ExpiredAt: func(s *string) *time.Time {
				if s != nil {
					expiredAt, _ := time.Parse(time.RFC3339, *s)
					return &expiredAt
				}
				return nil
			}(input.ExpiredAt),
		},
	}

	// 在 CRM 已經將完整的 URL 組合完畢，因此這裡只需要將 input.URI 寫到資料庫即可
	// 格式如： crm://14735dfa-5553-46cc-b4bd-405e711b223f/rnaseq-nf:v1.2.1
	if input.Scheme == "crm" {
		createInput.Resource.URI = input.URI
	}

	createOutput, err := storages.Use().CreateResource(ctx, createInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CreateResource(...)"),
			zap.Any(cnt.RequestID, requestID),
			zap.Any("input", createInput),
		).Error(err.Error())
		err = grpc.ErrorParser(err)
		return
	}

	output = m.storage2pb(&createOutput.Resource)
	return
}
