package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"
	"fmt"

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
DeleteTask 會依序檢查對應的每一個 Job 的 IsDeleted 是否為 true，如果有任何一個不是則回傳錯誤。
最後再進行刪除 Task(資料庫關聯相依 Jobs 一併刪除)。

errors:
- 14000000(internal server error)
- 14050004(you must delete %s job first)
*/
func (m *Method) DeleteTask(ctx context.Context, input *pb.DeleteTaskInput) (output *emptypb.Empty, err error) {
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

	// 利用 TaskID 取得所有 Jobs 並且依序停止 Jobs
	listJobsInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
		Where: []string{
			fmt.Sprintf("%s=%s", cnt.DBWhereTaskID, input.ID),
		},
	}
	listJobsOutput, listJobsErr := rds.ListJobs(listJobsInput, ctx)
	if listJobsErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListJobs(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listJobsInput),
		).Error(listJobsErr.Error())
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	for _, job := range listJobsOutput.Data {
		deleteJobInput := &pb.DeleteJobInput{
			ID:     job.ID,
			TaskID: input.ID,
		}
		if deleteJobErr := rds.DeleteJob(deleteJobInput, ctx); deleteJobErr != nil {
			zap.L().With(
				zap.String(cnt.Controller, "rds.DeleteJob(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", deleteJobInput),
			).Error(deleteJobErr.Error())
			return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}
	}

	updateInput := &common.UpdateTaskInput{
		ID: input.ID,
		UpdateData: &common.TaskUpdateInfo{
			IsDeleted: func(input bool) *bool {
				return &input
			}(true),
		},
	}
	if updateTaskErr := storages.Use().UpdateTask(ctx, updateInput); updateTaskErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().UpdateTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", updateInput),
		).Error(updateTaskErr.Error())
		return &emptypb.Empty{}, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return &emptypb.Empty{}, nil
}
