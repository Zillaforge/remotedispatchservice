package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
DeleteTaskResourceMountRelation 呼叫 DeleteTaskResourceMountRelation Storage Function，
刪除 TaskResourceMountRelation 資料表中指定 ID 的 TaskResourceMountRelation。
若 ID 不存在則不回傳錯誤訊息。

errors:
- 14000000(internal server error)
*/
func (m *Method) DeleteTaskResourceMountRelation(ctx context.Context, input *pb.DeleteTaskResourceMountRelationInput) (output *emptypb.Empty, err error) {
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
	deleteTaskResourceMountRelationInput := &common.DeleteTaskResourceMountRelationInput{
		TaskID:     input.TaskID,
		ResourceID: input.ResourceID,
	}
	if deleteTaskResourceMountRelationErr := storages.Use().DeleteTaskResourceMountRelation(ctx, deleteTaskResourceMountRelationInput); deleteTaskResourceMountRelationErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().DeleteTaskResourceMountRelation(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteTaskResourceMountRelationInput),
		).Error(deleteTaskResourceMountRelationErr.Error())
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return &emptypb.Empty{}, nil
}
