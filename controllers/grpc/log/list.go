package job

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"RemoteDispatchService/utility/querydecoder"
	"context"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type ListLogsWhere struct {
	JobID *string `where:"job-id"`
	querydecoder.Query
	_ struct{}
}

/*
ListLogs 回傳指定 Job 運行後的紀錄檔列表，
最多單次顯示 100 筆，若 Limit 值大於 100，則系統自動更改為 100。

errors:
- 14000000(internal server error)
- 14000003(where binding error)
- 14050000(job not found)
- 14090000(job id is required)
*/
func (m *Method) ListLogs(ctx context.Context, input *pb.ListInput) (output *pb.ListLogsOutput, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	_, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":  &input,
			"output": &output,
			"error":  &err,
		},
	)
	output = &pb.ListLogsOutput{}

	whereInput := ListLogsWhere{}
	if shouldBindWhereSliceErr := querydecoder.ShouldBindWhereSlice(&whereInput, input.Where); shouldBindWhereSliceErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "querydecoder.ShouldBindWhereSlice(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input.where", input.Where),
		).Error(shouldBindWhereSliceErr.Error())
		return nil, tkErr.New(cCnt.GRPCWhereBindingErr).WithInner(shouldBindWhereSliceErr)
	}

	if whereInput.JobID == nil {
		return nil, tkErr.New(cCnt.GRPCLogJobIDIsRequiredErr)
	}

	if input.Limit >= 100 {
		input.Limit = 100
	}

	name := filepath.Join(mviper.GetString("dispatch.system_path"), "logs", *whereInput.JobID)
	entries, readDirErr := os.ReadDir(name)
	if readDirErr != nil {
		if os.IsNotExist(readDirErr) {
			return nil, tkErr.New(cCnt.GRPCJobNotFoundErr)
		}
		zap.L().With(
			zap.String(cnt.GRPC, "os.ReadDir(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("name", name),
		).Error(readDirErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr).WithInner(readDirErr)
	}
	output.Count = int64(len(entries))
	for index, entity := range entries {
		if input.Offset != 0 && index < int(input.Offset) {
			continue
		}
		output.Data = append(output.Data, entity.Name())
		if len(output.Data) == int(input.Limit) {
			break
		}
	}
	return output, nil
}
