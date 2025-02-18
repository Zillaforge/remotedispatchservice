package job

import (
	"RemoteDispatchService/executor"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	cnt "RemoteDispatchService/constants"
	execCom "RemoteDispatchService/executor/common"

	"github.com/google/uuid"
	"pegasus-cloud.com/aes/toolkits/mviper"

	"go.uber.org/zap"
	"golang.org/x/exp/slices"

	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
CreateJob 呼叫 CreateJob Storage Function 建立一筆 Job，
參數只有 OutputURI 與 TaskID 兩個參數，
Provider 則是函式內是透過 TaskID 取得對應的 Provider 作為 Job Provider

errors:
- 14000000(internal server error)
- 14040000(task not found)
- 14050001(job scheme is invalid)
- 14050006(Invalid generic resource (gres) specification)
*/
func (m *Method) CreateJob(ctx context.Context, input *pb.CreateJobInput) (output *pb.JobInfo, err error) {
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

	// 取得 Task 的 Provider
	getTaskInput := &pb.GetTaskInput{
		ID: input.TaskID,
	}
	getTaskOutput, getTaskErr := rds.GetTaskDetail(getTaskInput, ctx)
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
	var outputURI *string = new(string)
	if input.OutputURI != nil && input.Scheme != nil {
		// check the input schema exist in migrator_rules namespace's input
		allowScheme := mviper.GetStringSlice(fmt.Sprintf("dispatch.migrator_rules.%s.output", getTaskOutput.TaskInfo.Namespace))
		if !slices.Contains(allowScheme, *input.Scheme) {
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
				zap.Any("allow scheme", allowScheme),
				zap.String("scheme", *input.Scheme),
			).Error(cCnt.GRPCJobSchemeInvalidErrMsg)
			return nil, tkErr.New(cCnt.GRPCJobSchemeInvalidErr)
		}
		uri := url.URL{
			Scheme: *input.Scheme,
			Host:   getTaskOutput.TaskInfo.ProjectID,
			Path:   *input.OutputURI,
		}
		*outputURI = uri.String()
	} else {
		allowScheme := mviper.GetStringSlice(fmt.Sprintf("dispatch.migrator_rules.%s.output", getTaskOutput.TaskInfo.Namespace))
		*outputURI = fmt.Sprintf("%s://", allowScheme[0])
	}

	// check the all relation resource is contain image type
	imageTypeResource := false
	for _, relation := range getTaskOutput.TaskResourceDetailInfos {
		getResourceInput := &pb.GetResourceInput{
			ID: relation.TaskResourceMountRelationInfo.ResourceID,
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
		if getResourceOutput.Type == cnt.ResourceTypeImage {
			imageTypeResource = true
		}
	}
	// all resource no image type
	if !imageTypeResource {
		return nil, tkErr.New(cCnt.GRPCTaskMissingImageTypeResourceErr)
	}

	// generate the job uuid
	jobID := uuid.Must(uuid.NewRandom()).String()

	// 記錄當前時間
	current := time.Now()

	// call the slurm api
	createJobInput := &execCom.CreateJobInput{
		JobID:      jobID,
		TaskID:     input.TaskID,
		FlavorID:   getTaskOutput.FlavorInfo.ID,
		SkeletonID: getTaskOutput.SkeletonInfo.ID,
	}
	// check provider exist
	provider, ok := executor.GetProvider(getTaskOutput.TaskInfo.Provider)
	if !ok {
		zap.L().With(
			zap.String(cnt.GRPC, "executor.GetProvider(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("provider", getTaskOutput.TaskInfo.Provider),
		).Error("provider not found")
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	createJobOutput, createJobErr := provider.CreateJob(ctx, createJobInput)
	if createJobErr != nil {
		if e, ok := tkErr.IsError(createJobErr); ok {
			switch e.Code() {
			case cnt.ExecutorInvalidGenericResourceSpecificationErrCode:
				return nil, tkErr.New(cCnt.GRPCJobInvalidGenericResourceSpecificationErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "provider.CreateJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createJobInput),
		).Error(createJobErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	// 紀錄job至資料庫
	// 只能寫入 OutputURI 與 TaskID
	createJobToDBInput := &common.CreateJobInput{
		Job: tables.Job{
			ID: jobID,
			Extra: func(input time.Time) (output []byte) {
				marshalInput := &common.JobExtra{
					LastCalculatedAt: input,
				}
				marshalOutput, marshalErr := json.Marshal(marshalInput)
				if marshalErr != nil {
					zap.L().With(
						zap.String(cnt.GRPC, "json.Marshal(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", marshalInput),
					).Error(marshalErr.Error())
					return nil
				}
				return marshalOutput
			}(current),
			OutputURI: outputURI,
			RefTarget: &createJobOutput.JobID,
			TaskID:    input.TaskID,
			Provider:  getTaskOutput.TaskInfo.Provider,
			Status:    execCom.JobPendingState,
		},
	}
	createJobToDBOutput, createJobToDBErr := storages.Use().CreateJob(ctx, createJobToDBInput)
	if createJobToDBErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CreateJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createJobToDBInput),
		).Error(createJobToDBErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	// record the resource being usage
	for _, d := range getTaskOutput.TaskResourceDetailInfos {
		createJobResourceUsageInput := &common.CreateJobResourceUsageInput{
			JobResourceUsage: tables.JobResourceUsage{
				JobID:      jobID,
				ResourceID: d.ResourceInfo.ID,
			},
		}
		if _, createJobResourceUsageErr := storages.Use().CreateJobResourceUsage(ctx, createJobResourceUsageInput); createJobResourceUsageErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "storages.Use().CreateJobResourceUsage(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", createJobToDBOutput),
			).Error(createJobResourceUsageErr.Error())
		}
	}

	return m.storage2pb(&createJobToDBOutput.Job), nil
}
