package flavor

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

func (m *Method) ListFlavors(ctx context.Context, input *pb.ListInput) (output *pb.ListFlavorsOutput, err error) {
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
	output = &pb.ListFlavorsOutput{}

	// binding the list where parameter
	whereInput := common.FlavorWhere{}
	if bindingErr := querydecoder.ShouldBindWhereSlice(&whereInput, input.Where); bindingErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "querydecoder.ShouldBindWhereSlice(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input.where", input.Where),
		).Error(bindingErr.Error())
		err = grpc.ErrorParser(bindingErr)
		return
	}

	countInput := &common.CountFlavorInput{
		Where: whereInput,
	}
	countOutput, err := storages.Use().CountFlavor(ctx, countInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CountFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", countInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	output.Count = countOutput.Count

	listInput := &common.ListFlavorsInput{
		Pagination: common.Paginate(input.Limit, input.Offset),
		Where:      whereInput,
	}
	listOutput, err := storages.Use().ListFlavors(ctx, listInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().ListFlavors(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	for _, model := range listOutput.Flavors {
		output.Data = append(output.Data, m.storage2pb(&model))
	}
	return
}
