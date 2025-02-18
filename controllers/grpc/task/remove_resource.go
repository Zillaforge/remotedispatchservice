package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
RemoveResourcesFromTask 根據傳入的 TaskResourceMountRelationInfo 陣列，一筆一筆呼叫deleteTaskResourceMountRelation

errors:
- 14000000(internal server error)
*/
func (m *Method) RemoveResourceFromTask(ctx context.Context, input *pb.RemoveResourceFromTaskInput) (output *emptypb.Empty, err error) {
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

	// delete the task resource mount relation
	deleteInput := &pb.DeleteTaskResourceMountRelationInput{
		TaskID:     input.TaskID,
		ResourceID: input.ResourceID,
	}
	if deleteErr := rds.DeleteTaskResourceMountRelation(deleteInput, ctx); deleteErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.DeleteTaskResourceMountRelation(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(deleteErr.Error())
		return nil, deleteErr
	}
	return &emptypb.Empty{}, nil
}
