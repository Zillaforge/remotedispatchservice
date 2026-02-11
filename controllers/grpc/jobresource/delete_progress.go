package jobresource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/cache"
	cacheCom "RemoteDispatchService/modules/cache/common"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) DeleteJobResourceProgress(ctx context.Context, input *pb.DeleteJobResourceInput) (output *emptypb.Empty, err error) {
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
	deleteInput := &cacheCom.DeleteInput{
		Key: input.ID,
	}
	if deleteErr := cache.Use().Delete(ctx, deleteInput); deleteErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "cache.Use().Delete(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(deleteErr.Error())
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return &emptypb.Empty{}, nil
}
