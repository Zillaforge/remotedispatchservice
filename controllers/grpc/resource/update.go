package resource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/grpc"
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
UpdateResource 根據 ID 更新 Description, Extra, Status, ExpiredAt 與 LastSyncAt

errors:
- 14000000(internal server error)
- 14010003(resource not found)
*/
func (m *Method) UpdateResource(ctx context.Context, input *pb.UpdateResourceInput) (output *pb.ResourceInfo, err error) {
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
	output = &pb.ResourceInfo{}

	updateInput := &common.UpdateResourceInput{
		ID: input.ID,
		UpdateData: &common.ResourceUpdateInfo{
			Description: input.Description,
			Extra: func() *[]byte {
				if len(input.Extra) != 0 {
					return &input.Extra
				}
				return nil
			}(),
			Status: input.Status,
		},
	}

	if input.ExpiredAt != nil {
		if *input.ExpiredAt == "" {
			// if the ExpiredAt is setting ""
			updateInput.UpdateData.ExpiredAt = &time.Time{}
		} else {
			expiredAt, _ := time.Parse(time.RFC3339, *input.ExpiredAt)
			if time.Now().After(expiredAt) {
				err = tkErr.New(cCnt.GRPCResourceExpiredAtTimeErr)
				zap.L().With(
					zap.String(cnt.RequestID, requestID),
					zap.Any("expiredAt", expiredAt),
				).Error(err.Error())
				return
			}
			updateInput.UpdateData.ExpiredAt = &expiredAt
		}
	}

	if input.LastSyncAt != "" {
		updateInput.UpdateData.LastSyncAt, _ = time.Parse(time.RFC3339, input.LastSyncAt)
	}

	err = storages.Use().UpdateResource(ctx, updateInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().UpdateResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("updateInput", updateInput),
		).Error(err.Error())
		err = grpc.ErrorParser(err)
		return
	}

	return m.GetResource(ctx, &pb.GetResourceInput{ID: input.ID})
}
