package jobresource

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

func (m *Method) UpdateJobResource(ctx context.Context, input *pb.UpdateJobResourceInput) (output *pb.JobResourceInfo, err error) {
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

	updateInput := &common.UpdateJobResourceInput{
		ID: input.ID,
		UpdateData: &common.JobResourceUpdateInfo{
			Status: input.Status,
			Extra: func() *[]byte {
				if len(input.Extra) != 0 {
					return &input.Extra
				}
				return nil
			}(),
		},
	}

	if err = storages.Use().UpdateJobResource(ctx, updateInput); err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().UpdateJobResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("updateInput", updateInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.GetJobResource(ctx, &pb.GetJobResourceInput{ID: input.ID})
}
