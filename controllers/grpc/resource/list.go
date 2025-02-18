package resource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
	fsmRes "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/querydecoder"
	"context"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (m *Method) ListResources(ctx context.Context, input *pb.ListInput) (output *pb.ListResourcesOutput, err error) {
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
	output = &pb.ListResourcesOutput{}

	// binding the list where parameter
	whereInput := common.ResourceWhere{}
	if bindingErr := querydecoder.ShouldBindWhereSlice(&whereInput, input.Where); bindingErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "querydecoder.ShouldBindWhereSlice(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input.where", input.Where),
		).Error(bindingErr.Error())
		err = grpc.ErrorParser(bindingErr)
		return
	}

	countInput := &common.CountResourceInput{
		Where: whereInput,
	}
	countOutput, err := storages.Use().CountResource(ctx, countInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CountResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", countInput),
		).Error(err.Error())
		err = grpc.ErrorParser(err)
		return
	}
	output.Count = countOutput.Count

	listInput := &common.ListResourcesInput{
		Pagination: common.Paginate(input.Limit, input.Offset),
		Where:      whereInput,
	}
	listOutput, err := storages.Use().ListResources(ctx, listInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().ListResources(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(err.Error())
		err = grpc.ErrorParser(err)
		return
	}

	output.Count = countOutput.Count

	for _, resource := range listOutput.Resources {
		r := m.storage2pb(&resource)

		// 若 Resource Status 為 migrating，則需要取得搬移進度，並且更新至 transferring field
		if r.Status == fsmRes.MigratingState {
			getResourceProgressInput := &pb.GetResourceInput{
				ID: resource.ID,
			}
			getResourceProgressOutput, getResourceProgressErr := rds.GetResourceProgress(getResourceProgressInput, ctx)
			if getResourceProgressErr != nil {
				if e, ok := tkErr.IsError(getResourceProgressErr); ok {
					switch e.Code() {
					case cCnt.GRPCProgressNotFoundErrCode:
						// 若當前無上傳進度，則 transferring field 留空
						output.Data = append(output.Data, r)
						continue
					}
				}
				zap.L().With(
					zap.String(cnt.GRPC, "rds.GetResourceProgress(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", getResourceProgressInput),
				).Error(getResourceProgressErr.Error())
				return nil, tkErr.New(cCnt.GRPCInternalServerErr)
			}
			r.TransferringType = getResourceProgressOutput.Type
			r.Transferring = getResourceProgressOutput.Data
		}

		output.Data = append(output.Data, r)
	}
	return
}
