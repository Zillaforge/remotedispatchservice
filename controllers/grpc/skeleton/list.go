package skeleton

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/querydecoder"
	"context"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) ListSkeletons(ctx context.Context, input *pb.ListInput) (output *pb.ListSkeletonsOutput, err error) {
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
	output = &pb.ListSkeletonsOutput{}

	// binding the list where parameter
	whereInput := common.SkeletonWhere{}
	if bindingErr := querydecoder.ShouldBindWhereSlice(&whereInput, input.Where); bindingErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "querydecoder.ShouldBindWhereSlice(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input.where", input.Where),
		).Error(bindingErr.Error())
		return output, grpc.WhereErrorParser(bindingErr)
	}

	countInput := &common.CountSkeletonInput{
		Where: whereInput,
	}
	countOutput, err := storages.Use().CountSkeleton(ctx, countInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CountFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", countInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	output.Count = countOutput.Count

	listInput := &common.ListSkeletonsInput{
		Pagination: common.Paginate(input.Limit, input.Offset),
		Where:      whereInput,
	}
	listOutput, err := storages.Use().ListSkeletons(ctx, listInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().ListSkeletons(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	for _, skeleton := range listOutput.Skeletons {
		output.Data = append(output.Data, m.storage2pb(&skeleton))
	}
	return
}
