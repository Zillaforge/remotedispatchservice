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

func (m *Method) UpdateSkeleton(ctx context.Context, input *pb.UpdateSkeletonInput) (output *pb.SkeletonInfo, err error) {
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

	updateInput := &common.UpdateSkeletonInput{
		ID: input.ID,
		UpdateData: &common.SkeletonUpdateInfo{
			Description: input.Description,
			Source:      input.Source,
			Enable:      input.Enable,
		},
	}
	//;fmt.Println(updateInput.UpdateData)
	if err = storages.Use().UpdateSkeleton(ctx, updateInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().UpdateSkeleton(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("updateInput", updateInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}
	return m.GetSkeleton(ctx, &pb.GetSkeletonInput{ID: input.ID})
}
