package job

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"
	"time"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
UpdateJob 只能更新 Extra, RefTarget, Status, IsCalculated, IsDeleted, StartedAt 與 EndedAt，
更新時，若 Job ID 不存在呼叫 storage.Use().Update(...) 不會發生錯誤，
在最後 m.GetJob(...) 會有 job not found 錯誤訊息

errors:
- 14000000(internal server error)
- 14050000(job not found)
*/
func (m *Method) UpdateJob(ctx context.Context, input *pb.UpdateJobInput) (output *pb.JobInfo, err error) {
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

	// 只能更新 Extra, RefTarget, Status, StartedAt 與 EndedAt
	updateInput := &common.UpdateJobInput{
		ID:     input.ID,
		TaskID: input.TaskID,
		UpdateData: &common.JobUpdateInfo{
			Extra: func() *[]byte {
				if len(input.Extra) != 0 {
					return &input.Extra
				}
				return nil
			}(),
			RefTarget:    input.RefTarget,
			Status:       input.Status,
			IsCalculated: input.IsCalculated,
			IsDeleted:    input.IsDeleted,
			IsTerminated: input.IsTerminated,
		},
	}
	if input.StartedAt != "" {
		updateInput.UpdateData.StartedAt, _ = time.Parse(time.RFC3339, input.StartedAt)
	}
	if input.EndedAt != "" {
		updateInput.UpdateData.EndedAt, _ = time.Parse(time.RFC3339, input.EndedAt)
	}

	if err = storages.Use().UpdateJob(ctx, updateInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().UpdateJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("updateInput", updateInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.GetJob(ctx, &pb.GetJobInput{ID: input.ID})
}
