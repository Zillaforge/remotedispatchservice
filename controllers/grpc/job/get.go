package job

import (
	cnt "RemoteDispatchService/constants"
	execCom "RemoteDispatchService/executor/common"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"
	"fmt"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
GetJob 呼叫 GetJob Storage Function 取得指定 ID 的 Job，
若 Job 不存在則回傳 job not found 錯誤訊息

errors:
- 14000000(internal server error)
- 14050000(job not found)
*/
func (m *Method) GetJob(ctx context.Context, input *pb.GetJobInput) (output *pb.JobInfo, err error) {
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

	getInput := &common.GetJobInput{
		ID:     input.ID,
		TaskID: input.TaskID,
	}
	getOutput, err := storages.Use().GetJob(ctx, getInput)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			case cnt.StorageJobNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCJobNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().GetJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	output = m.storage2pb(&getOutput.Job)

	if getOutput.Job.Status == execCom.JobCompletedState {
		listJobResourcesInput := &pb.ListInput{
			Where:  []string{fmt.Sprintf("job-id=%s", input.ID)},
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
				output.TransferringInfos = append(output.TransferringInfos, transferInfo)
			}
		}
	}

	return
}
