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
	iamPB "pegasus-cloud.com/aes/pegasusiamclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	"pegasus-cloud.com/aes/toolkits/tracer"
)

func UnmarshalDeleteProject(input *ecCom.Data) (output *iamPB.ProjectID) {
	output = &iamPB.ProjectID{}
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

func DeleteProject(ctx context.Context, input *iamPB.ProjectID) {
	zap.L().Info(fmt.Sprintf("Received %s event", EventDeleteProject))
	var (
		funcName  = fmt.Sprintf("Consumed %s event", EventDeleteProject)
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":      &input,
			"Request-ID": &requestID,
		},
	)

	// 檢查冗余 Tasks
	listTasksInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
		Where:  []string{fmt.Sprintf("%s=%s", cnt.DBWhereProjectID, input.ID)},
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
		zap.L().Info(fmt.Sprintf("Task %s was deleted", task.ID))
	}

	// 檢查冗余 Resources
	listResourcesInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
		Where:  []string{fmt.Sprintf("%s=%s", cnt.DBWhereProjectID, input.ID)},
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
		zap.L().Info(fmt.Sprintf("Resource %s was deleted", resource.ID))
	}
}
