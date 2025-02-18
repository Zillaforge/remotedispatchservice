package job

import (
	cnt "RemoteDispatchService/constants"
	execCom "RemoteDispatchService/executor/common"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/querydecoder"
	"context"
	"fmt"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
ListJobs 呼叫 ListJobs Storage Function 取得符合條件的 Jobs 資訊

errors:
- 14000000(internal server error)
- 14000003(where binding error)
*/
func (m *Method) ListJobs(ctx context.Context, input *pb.ListInput) (output *pb.ListJobsOutput, err error) {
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
	output = &pb.ListJobsOutput{}

	whereInput := common.JobJoinTaskWhere{}
	if shouldBindWhereSliceErr := querydecoder.ShouldBindWhereSlice(&whereInput, input.Where); shouldBindWhereSliceErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "querydecoder.ShouldBindWhereSlice(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input.where", input.Where),
		).Error(shouldBindWhereSliceErr.Error())
		return nil, tkErr.New(cCnt.GRPCWhereBindingErr).WithInner(shouldBindWhereSliceErr)
	}

	countJobInput := &common.CountJobInput{
		Where: whereInput,
	}
	countJobOutput, countJobErr := storages.Use().CountJob(ctx, countJobInput)
	if countJobErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CountJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", countJobInput),
		).Error(countJobErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	output.Count = countJobOutput.Count

	listJobsInput := &common.ListJobsInput{
		Pagination: common.Paginate(input.Limit, input.Offset),
		Where:      whereInput,
	}
	listJobsOutput, listJobsErr := storages.Use().ListJobs(ctx, listJobsInput)
	if listJobsErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().ListJobs(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listJobsInput),
		).Error(listJobsErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	for _, job := range listJobsOutput.Jobs {
		r := m.storage2pb(&job)

		// 若 Resource Status 為 migrating，則需要取得搬移進度，並且更新至 transferring field
		if job.Status == execCom.JobCompletedState {
			listJobResourcesInput := &pb.ListInput{
				Where:  []string{fmt.Sprintf("job-id=%s", job.ID)},
				Limit:  -1,
				Offset: 0,
			}
			listJobResourcesOutput, listJobResourcesErr := rds.ListJobResources(listJobResourcesInput, ctx)
			if listJobResourcesErr != nil {
				zap.L().With(
					zap.String(cnt.GRPC, "rds.ListJobResources(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", listJobResourcesInput),
				).Error(listJobResourcesErr.Error())
			} else {
				for _, jobResource := range listJobResourcesOutput.Data {
					transferInfo := &pb.TransferringInfo{
						TransferringType: jobResource.TransferringType,
						Transferring:     jobResource.Transferring,
					}
					r.TransferringInfos = append(r.TransferringInfos, transferInfo)
				}
			}
		}
		output.Data = append(output.Data, r)
	}
	return output, nil
}
