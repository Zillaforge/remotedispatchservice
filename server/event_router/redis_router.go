package eventrouter

import (
	cnt "RemoteDispatchService/constants"
	eventConsumeCom "RemoteDispatchService/modules/eventconsume/common"
	"encoding/json"

	iamCtl "RemoteDispatchService/controllers/iamconsumer"

	"go.uber.org/zap"
	"github.com/Zillaforge/toolkits/tracer"
)

func IAMConsumerRouter(message interface{}) {
	input := &eventConsumeCom.Data{}
	if err := json.Unmarshal([]byte(message.(string)), input); err != nil {
		zap.L().With(
			zap.String(cnt.Server, "json.Unmarshal(...)"),
			zap.Any("payloadData", input),
		).Error(err.Error())
		return
	}

	// Request ID 夾帶在 EventPublish gRPC Plugin 的 Payload 的 metadata 中
	requestID := tracer.EmptyRequestID
	if input.Metadata[cnt.RequestID] != requestID {
		requestID = input.Metadata[cnt.RequestID]
	}
	ctx := tracer.StartEntryContext(requestID)

	switch input.Action {
	case iamCtl.EventSyncProjects:
		iamCtl.SyncProjects(ctx, iamCtl.UnmarshalSyncProjects(input))
	case iamCtl.EventDeleteProject:
		iamCtl.DeleteProject(ctx, iamCtl.UnmarshalDeleteProject(input))
	}
}

func RDSConsumerRouter(message interface{}) {
	var input = &eventConsumeCom.Data{}
	if err := json.Unmarshal([]byte(message.(string)), input); err != nil {
		zap.L().With(
			zap.String(cnt.Server, "json.Unmarshal(...)"),
			zap.Any("payloadData", input),
		).Error(err.Error())
		return
	}

	// Request ID 夾帶在 EventPublish gRPC Plugin 的 Payload 的 metadata 中
	// requestID := tracer.EmptyRequestID
	// if input.Metadata[cnt.RequestID] != requestID {
	// 	requestID = input.Metadata[cnt.RequestID]
	// }
	// ctx := tracer.StartEntryContext(requestID)

	switch input.Action {
	}
}
