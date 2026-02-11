package flavor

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

// UpdateFlavor ...
func (m *Method) UpdateFlavor(ctx context.Context, input *pb.UpdateFlavorInput) (output *pb.FlavorInfo, err error) {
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

	updateInput := &common.UpdateFlavorInput{
		ID: input.ID,
		UpdateData: &common.FlavorUpdateInfo{
			MetaData: func() *[]byte {
				if len(input.MetaData) != 0 {
					return &input.MetaData
				}
				return nil
			}(),
		},
	}

	if err = storages.Use().UpdateFlavor(ctx, updateInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().UpdateFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("updateInput", updateInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.GetFlavor(ctx, &pb.GetFlavorInput{ID: input.ID})
}
