package flavor

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

/*
GetFlavor 負責從資料庫回傳指定 Flavor ID 的 Flavor 資訊

errors:
- 14000000(internal server error)
- 14020000(flavor not found)
*/
func (m *Method) GetFlavor(ctx context.Context, input *pb.GetFlavorInput) (output *pb.FlavorInfo, err error) {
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

	getInput := &common.GetFlavorInput{
		ID: input.ID,
	}
	getOutput, err := storages.Use().GetFlavor(ctx, getInput)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			case cnt.StorageFlavorNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCFlavorNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().GetFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.storage2pb(&getOutput.Flavor), nil
}
