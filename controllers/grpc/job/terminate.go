package job

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/executor"
	execCom "RemoteDispatchService/executor/common"
	"RemoteDispatchService/utility"
	"context"
	"strconv"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
TerminateJob 發送終止job動作的 API 給slurm，
檢查當前 job 狀態，若是為不能terminate的狀態則返回失敗訊息。

errors:
- 14000000(internal server error)
- 14050002(job status can not be terminate)
*/
func (m *Method) TerminateJob(ctx context.Context, input *pb.TerminateJobInput) (output *emptypb.Empty, err error) {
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

	// get the jobInfo
	getJobInput := &pb.GetJobInput{ID: input.ID, TaskID: input.TaskID}
	getJobOutput, err := rds.GetJob(getJobInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "rds.GetJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getJobInput),
		).Error(err.Error())
		return nil, err
	}
	if getJobOutput.RefTarget == nil {
		zap.L().With(
			zap.String(cnt.GRPC, "check RefTarget"),
			zap.String(cnt.RequestID, requestID),
		).Error("RefTarget is nil")
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	ref, _ := strconv.Atoi(*getJobOutput.RefTarget)
	// job status need pending or running can send signal kill job
	if getJobOutput.Status != execCom.JobPendingState && getJobOutput.Status != execCom.JobRunningState || getJobOutput.IsTerminated {
		err = tkErr.New(cCnt.GRPCJobStateCannotBeTerminateErr)
		zap.L().With(
			zap.String(cnt.GRPC, "check job status"),
			zap.String(cnt.RequestID, requestID),
			zap.String("job status", getJobOutput.Status),
		).Error(err.Error())
		return nil, err
	}

	// check provider exist
	provider, ok := executor.GetProvider(getJobOutput.Provider)
	if !ok {
		zap.L().With(
			zap.String(cnt.GRPC, "executor.GetProvider(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("provider", getJobOutput.Provider),
		).Error("provider not found")
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	// call provider delete slurm job
	deleteJobInput := &execCom.DeleteJobInput{JobID: ref}
	if _, err := provider.DeleteJob(ctx, deleteJobInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "provider.DeleteJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("deleteJobInput", deleteJobInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	// update the job is_terminated to true
	updateJobInput := &pb.UpdateJobInput{
		ID: input.ID,
		IsTerminated: func(input bool) *bool {
			return &input
		}(true),
	}
	if _, err := rds.UpdateJob(updateJobInput, ctx); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "rds.UpdateJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("updateJobInput", updateJobInput),
		).Error(err.Error())
	}
	return &emptypb.Empty{}, nil
}
