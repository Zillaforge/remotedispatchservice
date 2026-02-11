package iamconsumer

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/logger"
	ecCom "RemoteDispatchService/modules/eventconsume/common"
	"RemoteDispatchService/utility"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"go.uber.org/zap"
	iamPB "github.com/Zillaforge/pegasusiamclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	"github.com/Zillaforge/toolkits/tracer"
)

func UnmarshalSyncProjects(input *ecCom.Data) (output *iamPB.ListProjectOutput) {
	output = &iamPB.ListProjectOutput{}
	if input.Request != nil {
		switch v := input.Request.(type) {
		case string:
			// 暫時只支援 gRPC EventPublish 記錄 EventLog
			decodedData, _ := base64.StdEncoding.DecodeString(v)
			json.Unmarshal(decodedData, output)
			logger.Use().Info(fmt.Sprintf("%s | %s | %s | %s",
				input.Metadata[tracer.RequestID],
				"FromIAM",
				input.Action,
				decodedData,
			))
		default:
			zap.L().Warn(fmt.Sprintf("Received the message format of %s action is invalid", input.Action))
		}
	}
	return output
}

func SyncProjects(ctx context.Context, input *iamPB.ListProjectOutput) {
	zap.L().Info(fmt.Sprintf("Received %s event", EventSyncProjects))
	var (
		funcName  = fmt.Sprintf("Consumed %s event", EventSyncProjects)
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":      &input,
			"Request-ID": &requestID,
		},
	)

	// iamProjectMap 儲存當前 IAM 的 Projects，並且標記為 true
	iamProjectMap := make(map[string]bool)
	for _, project := range input.Data {
		iamProjectMap[project.ID] = true
	}

	// 檢查冗余 Tasks
	listTasksInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
	}
	listTasksOutput, listTasksErr := rds.ListTasks(listTasksInput, ctx)
	if listTasksErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, `rds.ListTasks(...)`),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listTasksInput),
		).Error(listTasksErr.Error())
		return
	}
	for _, task := range listTasksOutput.Data {
		// 若 Task 的 ProjectID 在 iamProjectMap 為 false 或不存在，則執行刪除
		if !iamProjectMap[task.ProjectID] {
			deleteTaskInput := &pb.DeleteTaskInput{
				ID: task.ID,
			}
			if deleteTaskErr := rds.DeleteTask(deleteTaskInput, ctx); deleteTaskErr != nil {
				// 若刪除失敗，則印錯誤訊息後繼續掃描下一筆
				zap.L().With(
					zap.String(cnt.Controller, `rds.DeleteTask(...)`),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", deleteTaskInput),
				).Error(deleteTaskErr.Error())
				continue
			}
			zap.L().Info(fmt.Sprintf("Task %s is deleted", task.ID))
		}
	}

	// 檢查冗余 Resources
	listResourcesInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
	}
	listResourceOutput, listResourceErr := rds.ListResources(listResourcesInput, ctx)
	if listResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, `rds.ListResources(...)`),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listResourcesInput),
		).Error(listResourceErr.Error())
		return
	}
	for _, resource := range listResourceOutput.Data {
		// 若 Resource 的 ProjectID 在 iamProjectMap 為 false 或不存在，則執行刪除
		if !iamProjectMap[resource.ProjectID] {
			deleteResourceInput := &pb.DeleteResourceInput{
				ID: resource.ID,
			}
			if deleteResourceErr := rds.DeleteResource(deleteResourceInput); deleteResourceErr != nil {
				// 若刪除失敗，則印錯誤訊息後繼續掃描下一筆
				zap.L().With(
					zap.String(cnt.Controller, `rds.DeleteResource(...)`),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", deleteResourceInput),
				).Error(deleteResourceErr.Error())
				continue
			}
			zap.L().Info(fmt.Sprintf("Resource %s is deleted", resource.ID))
		}
	}
}
