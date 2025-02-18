package jobresource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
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

func (m *Method) DeleteJobResource(ctx context.Context, input *pb.DeleteJobResourceInput) (output *emptypb.Empty, err error) {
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
	output = grpc.EmptyPb
	// TODO check the status

	deleteInput := &common.DeleteJobResourceInput{
		DeleteWhere: common.DeleteJobResourceWhere{
			ID:    input.ID,
			JobID: input.JobID,
		},
	}
	err = storages.Use().DeleteJobResource(ctx, deleteInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().DeleteJobResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return
}
