package skeleton

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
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

func (m *Method) DeleteSkeleton(ctx context.Context, input *pb.DeleteSkeletonInput) (output *emptypb.Empty, err error) {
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

	deleteInput := &common.DeleteSkeletonInput{
		ID: input.ID,
	}
	if err = storages.Use().DeleteSkeleton(ctx, deleteInput); err != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			case cnt.StorageSkeletonInUseErrCode:
				return &emptypb.Empty{}, tkErr.New(cCnt.GRPCSkeletonAlreadyInUseErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().DeleteSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", deleteInput),
		).Error(err.Error())
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return &emptypb.Empty{}, nil
}
