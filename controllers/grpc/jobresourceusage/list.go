package jobresourceusage

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/querydecoder"
	"context"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (m *Method) ListJobResourceUsages(ctx context.Context, input *pb.ListInput) (output *pb.ListJobResourceUsagesOutput, err error) {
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
	output = &pb.ListJobResourceUsagesOutput{}

	// binding the list where parameter
	whereInput := common.JobResourceUsageWhere{}
	if bindingErr := querydecoder.ShouldBindWhereSlice(&whereInput, input.Where); bindingErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "querydecoder.ShouldBindWhereSlice(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input.where", input.Where),
		).Error(bindingErr.Error())
		return output, grpc.WhereErrorParser(bindingErr)
	}

	countInput := &common.CountJobResourceUsageInput{
		Where: whereInput,
	}
	countOutput, err := storages.Use().CountJobResourceUsage(ctx, countInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CountJobResourceUsage(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", countInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	output.Count = countOutput.Count

	listInput := &common.ListJobResourceUsagesInput{
		Pagination: common.Paginate(input.Limit, input.Offset),
		Where:      whereInput,
	}
	listOutput, err := storages.Use().ListJobResourceUsages(ctx, listInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().ListJobResourceUsages(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	for _, jobResourceUsage := range listOutput.JobResourceUsages {
		output.Data = append(output.Data, m.storage2pb(&jobResourceUsage))
	}
	return
}
