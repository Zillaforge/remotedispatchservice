package jobresource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (m *Method) GetJobResource(ctx context.Context, input *pb.GetJobResourceInput) (output *pb.JobResourceInfo, err error) {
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

	getInput := &common.GetJobResourceInput{
		ID: input.ID,
	}
	getOutput, err := storages.Use().GetJobResource(ctx, getInput)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			case cnt.StorageJobResourceNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCJobResourceNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().GetJobResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	output = m.storage2pb(&getOutput.JobResource)

	getJobResourceProgressInput := &pb.GetJobResourceInput{ID: input.ID}
	getJobResourceProgressOutput, getJobResourceProgressErr := rds.GetJobResourceProgress(getJobResourceProgressInput, ctx)
	if getJobResourceProgressErr != nil {
		if e, ok := tkErr.IsError(getJobResourceProgressErr); ok {
			switch e.Code() {
			case cCnt.GRPCProgressNotFoundErrCode:
				// 若當前無上傳進度，則直接回傳
				return output, nil
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "rds.GetJobResourceProgress(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getJobResourceProgressInput),
		).Error(getJobResourceProgressErr.Error())
	} else {
		output.TransferringType = getJobResourceProgressOutput.Type
		output.Transferring = getJobResourceProgressOutput.Data
	}
	return output, nil
}
