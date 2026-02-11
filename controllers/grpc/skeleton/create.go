package skeleton

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	"golang.org/x/exp/slices"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) CreateSkeleton(ctx context.Context, input *pb.SkeletonInfo) (output *pb.SkeletonInfo, err error) {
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

	// check the skeleton type is allow
	if !slices.Contains(cnt.SkeletonTypes, input.Type) {
		err = tkErr.New(cCnt.GRPCSkeletonTypeInvalidErr)
		zap.L().With(
			zap.String(cnt.RequestID, requestID),
			zap.String("type", input.Type),
		).Error(err.Error())
		return
	}

	createSkeletonInput := &common.CreateSkeletonInput{
		Skeleton: tables.Skeleton{
			ID:          input.ID,
			Name:        input.Name,
			Description: input.Description,
			Enable:      input.Enable,
			Source:      input.Source,
			Type:        input.Type,
		},
	}
	createSkeletonOutput, err := storages.Use().CreateSkeleton(ctx, createSkeletonInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CreateSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createSkeletonInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.storage2pb(&createSkeletonOutput.Skeleton), nil
}
