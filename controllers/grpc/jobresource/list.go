package jobresource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
	fsmJobRes "RemoteDispatchService/modules/fsmhandler/jobresource"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/querydecoder"
	"context"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) ListJobResources(ctx context.Context, input *pb.ListInput) (output *pb.ListJobResourcesOutput, err error) {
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
	output = &pb.ListJobResourcesOutput{}

	// binding the list where parameter
	whereInput := common.JobResourceWhere{}
	if bindingErr := querydecoder.ShouldBindWhereSlice(&whereInput, input.Where); bindingErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "querydecoder.ShouldBindWhereSlice(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input.where", input.Where),
		).Error(bindingErr.Error())
		err = grpc.ErrorParser(bindingErr)
		return
	}

	countInput := &common.CountJobResourceInput{
		Where: whereInput,
	}
	countOutput, err := storages.Use().CountJobResource(ctx, countInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CountJobResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", countInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	output.Count = countOutput.Count

	listInput := &common.ListJobResourcesInput{
		Pagination: common.Paginate(input.Limit, input.Offset),
		Where:      whereInput,
	}
	listOutput, err := storages.Use().ListJobResources(ctx, listInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().ListJobResources(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	output.Count = countOutput.Count

	for _, jobResource := range listOutput.JobResources {
		r := m.storage2pb(&jobResource)

		// 若 Resource Status 為 migrating，則需要取得搬移進度，並且更新至 transferring field
		if jobResource.Status == fsmJobRes.MigratingState {
			getJobResourceProgressInput := &pb.GetJobResourceInput{
				ID: jobResource.ID,
			}
			getJobResourceProgressOutput, getJobResourceProgressErr := rds.GetJobResourceProgress(getJobResourceProgressInput, ctx)
			if getJobResourceProgressErr != nil {
				if e, ok := tkErr.IsError(getJobResourceProgressErr); ok {
					switch e.Code() {
					case cCnt.GRPCProgressNotFoundErrCode:
						// 若當前無上傳進度，則 transferring field 留空
						output.Data = append(output.Data, r)
						continue
					}
				}
				zap.L().With(
					zap.String(cnt.GRPC, "rds.GetJobResourceProgress(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", getJobResourceProgressInput),
				).Error(getJobResourceProgressErr.Error())
			} else {
				r.TransferringType = getJobResourceProgressOutput.Type
				r.Transferring = getJobResourceProgressOutput.Data
			}
		}
		output.Data = append(output.Data, r)
	}
	return
}
