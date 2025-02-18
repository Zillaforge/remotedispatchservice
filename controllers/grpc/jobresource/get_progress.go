package jobresource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/cache"
	cacheCom "RemoteDispatchService/modules/cache/common"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
GetJobResourceProgress 透過指定的 Resource ID 取得對應的檔案搬遷進度。

errors:
- 14000000(internal server error)
- 14070000(progress not found)
*/
func (m *Method) GetJobResourceProgress(ctx context.Context, input *pb.GetJobResourceInput) (output *pb.JobResourceProgressInfo, err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	// 從 Cache Module 取得 Progress
	getInput := &cacheCom.GetInput{
		Key: input.ID,
	}

	getOutput, getErr := cache.Use().Get(ctx, getInput)
	if getErr != nil {
		if e, ok := tkErr.IsError(getErr); ok {
			switch e.Code() {
			case cnt.RedisModuleKeyNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCProgressNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "cache.Use().Get(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getInput),
		).Error(getErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	output = &pb.JobResourceProgressInfo{}
	if unmarshalErr := json.Unmarshal(getOutput.Value, output); unmarshalErr != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("data", string(getOutput.Value)),
		).Error(unmarshalErr.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr).WithInner(unmarshalErr)
	}
	return output, nil
}
