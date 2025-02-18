package jobresource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/cache"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"

	cacheCom "RemoteDispatchService/modules/cache/common"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
SetJobResourceProgress 將 Key/Value 更新至 memkvdb

errors:
- 14000000(internal server error)
*/
func (m *Method) SetJobResourceProgress(ctx context.Context, input *pb.SetJobResourceProgressInput) (output *emptypb.Empty, err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})
	value, marshalErr := json.Marshal(input.Data)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("v", input.Data),
		).Error(marshalErr.Error())
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr).WithInner(marshalErr)
	}
	setInput := &cacheCom.SetInput{
		Key:   input.ID,
		Value: value,
	}
	if setErr := cache.Use().Set(ctx, setInput); setErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "cache.Use().Set(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", setInput),
		).Error(setErr.Error())
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return &emptypb.Empty{}, nil
}
