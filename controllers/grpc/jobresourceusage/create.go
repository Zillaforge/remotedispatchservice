package jobresourceusage

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) CreateJobResourceUsage(ctx context.Context, input *pb.CreateJobResourceUsageInput) (output *pb.JobResourceUsageInfo, err error) {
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

	createJobResourceUsageInput := &common.CreateJobResourceUsageInput{
		JobResourceUsage: tables.JobResourceUsage{
			JobID:      input.JobID,
			ResourceID: input.ResourceID,
		},
	}
	createJobResourceUsageOutput, err := storages.Use().CreateJobResourceUsage(ctx, createJobResourceUsageInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CreateJobResourceUsage(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createJobResourceUsageInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.storage2pb(&createJobResourceUsageOutput.JobResourceUsage), nil
}
