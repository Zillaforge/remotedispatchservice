package skeleton

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
GetSkeleton 負責從資料庫回傳指定 Skeleton ID 的 Skeleton 資訊

errors:
- 14000000(internal server error)
- 14030000(skeleton not found)
*/
func (m *Method) GetSkeleton(ctx context.Context, input *pb.GetSkeletonInput) (output *pb.SkeletonInfo, err error) {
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

	getInput := &common.GetSkeletonInput{
		ID: input.ID,
	}
	getOutput, err := storages.Use().GetSkeleton(ctx, getInput)
	if err != nil {
		if e, ok := tkErr.IsError(err); ok {
			switch e.Code() {
			case cnt.StorageSkeletonNotFoundErrCode:
				return nil, tkErr.New(cCnt.GRPCSkeletonNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().GetSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return m.storage2pb(&getOutput.Skeleton), nil
}
