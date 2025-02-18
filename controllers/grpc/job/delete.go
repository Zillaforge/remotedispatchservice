package job

import (
	cnt "RemoteDispatchService/constants"
	execCom "RemoteDispatchService/executor/common"
	fsmRes "RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/modules/msgqueue"
	msgCom "RemoteDispatchService/modules/msgqueue/common"
	"RemoteDispatchService/storages"
	storCom "RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"

	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/emptypb"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	MessageBody struct {
		Method string `json:"method"`
		Action string `json:"action"`
		Body   Body   `json:"body"`
		_      struct{}
	}
	Body struct {
		JobID     string `json:"jobId"`
		ProjectID string `json:"projectId"`
		Provider  string `json:"provider"`
		_         struct{}
	}
)

/*
DeleteJob 若 HardDelete = true 則執行硬刪除，否則執行軟刪除
硬刪除：檢查 Job 1.已經被軟刪除，2.已經計價，3.包含的 JobResource 狀態是 finished
滿足以上條件則發送 DeleteJob 事件至 RMQ 讓 Migrator 清除 Slurm 端資料且同時清除資料庫資料
軟刪除：檢查 Job 狀態是否為 Running 或 Pending，若是則呼叫 Terminate 停止 Slurm 端 Job 運行後
在將資料庫中該筆 Job 的 IsDeleted 更改為 true

errors:
- 14000000(internal server error)
- 14050000(job not found)
- 14050004(you must soft-delete the %s job first)
- 14050007(pricing in progress)
- 14080004(job resource cannot be deleted, status is %s)
*/
func (m *Method) DeleteJob(ctx context.Context, input *pb.DeleteJobInput) (output *emptypb.Empty, err error) {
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
	getJobOutput, getJobErr := rds.GetJob(getJobInput, ctx)
	if getJobErr != nil {
		if e, ok := tkErr.IsError(getJobErr); ok {
			switch e.Code() {
			case cCnt.GRPCJobNotFoundErrCode:
				return &emptypb.Empty{}, tkErr.New(cCnt.GRPCJobNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "rds.GetJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getJobInput),
		).Error(getJobErr.Error())
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	if input.HardDelete {
		// 檢查 Job 是否已經被軟刪除
		if !getJobOutput.IsDeleted {
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCJobYouMustDeleteJobFirstErr, input.ID).With("id", input.ID)
		}
		if !getJobOutput.IsCalculated {
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCJobPricingInProgressErr, input.ID).With("id", input.ID)
		}

		// 取得 Job 的 Job Resources 並且檢查每個 Job Resource 的 Status
		listJobResourceInput := &pb.ListInput{
			Limit:  -1,
			Offset: 0,
			Where: []string{
				fmt.Sprintf("%s=%s", cnt.DBWhereJobID, input.ID),
			},
		}
		listJobResourceOutput, listJobResourceErr := rds.ListJobResources(listJobResourceInput, ctx)
		if listJobResourceErr != nil {
			zap.L().With(
				zap.String(cnt.Controller, "rds.ListJobResources(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", listJobResourceInput),
			).Error(listJobResourceErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}
		for _, jobResource := range listJobResourceOutput.Data {
			// Job Resource 的 Status 必須為 finished 才可以刪除
			if jobResource.Status != fsmRes.FinishedState {
				return &emptypb.Empty{}, tkErr.New(cCnt.GRPCJobResourceCannotBeDeletedErr, jobResource.ID).With("id", jobResource.ID)
			}
		}

		// 取得 Job 的 ProjectID 與 Provider
		getTaskInput := &pb.GetTaskInput{
			ID: getJobOutput.TaskID,
		}
		getTaskOutput, getTaskErr := rds.GetTask(getTaskInput, ctx)
		if getTaskErr != nil {
			zap.L().With(
				zap.String(cnt.Controller, "rds.GetTask(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getTaskInput),
			).Error(getTaskErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}

		// 發送 DeleteJob 至 RMQ Service，清除 Slurm 端資料
		message := MessageBody{
			Method: "Delete",
			Action: fmt.Sprintf("/job/%s", input.ID),
			Body: Body{
				JobID:     input.ID,
				ProjectID: getTaskOutput.ProjectID,
				Provider:  getTaskOutput.Provider,
			},
		}
		messageBody, marshalErr := json.Marshal(message)
		if marshalErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "json.Marshal(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("v", message),
			).Error(marshalErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr).WithInner(marshalErr)
		}
		queues := mviper.GetStringSlice("message_queue.event.queues")
		publishInput := &msgCom.SendMessageInput{
			Exchange:  cnt.QueueExchange,
			QueueName: queues[rand.Intn(len(queues))],
			Body:      messageBody,
		}
		if _, sendMessageErr := msgqueue.Use().SendMessage(ctx, publishInput); sendMessageErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "msgqueue.Use().SendMessage(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("publishInput", publishInput),
			).Error(sendMessageErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}

		// 刪除資料庫中的 Job Record
		deleteJobInput := &storCom.DeleteJobInput{
			ID:     input.ID,
			TaskID: input.TaskID,
		}
		if deleteJobErr := storages.Use().DeleteJob(ctx, deleteJobInput); deleteJobErr != nil {
			zap.L().With(
				zap.String(cnt.GRPC, "storages.Use().DeleteJob(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", deleteJobInput),
			).Error(deleteJobErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}
	} else {
		// job status need failed or completed or cancelled
		if getJobOutput.Status == execCom.JobRunningState ||
			getJobOutput.Status == execCom.JobPendingState {
			terminateJobInput := &pb.TerminateJobInput{
				ID:     input.ID,
				TaskID: input.TaskID,
			}
			if terminateJobErr := rds.TerminateJob(terminateJobInput, ctx); terminateJobErr != nil {
				zap.L().With(
					zap.String(cnt.Controller, "rds.TerminateJob(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", terminateJobInput),
				).Error(terminateJobErr.Error())
				return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
			}
		}

		// 將 Job 的 IsDeleted 由 false 改成 true
		updateJobInput := &pb.UpdateJobInput{
			ID: input.ID,
			IsDeleted: func(input bool) *bool {
				return &input
			}(true),
		}
		if _, updateJobErr := rds.UpdateJob(updateJobInput, ctx); updateJobErr != nil {
			zap.L().With(
				zap.String(cnt.Controller, "rds.UpdateJob(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", updateJobInput),
			).Error(updateJobErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}
	}
	return &emptypb.Empty{}, nil
}
