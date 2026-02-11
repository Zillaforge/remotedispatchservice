package resource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/fsmhandler/resource"
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/utility"
	"context"

	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

/*
GetResource 用指定 ID 取得對應 Resource 資訊並回傳

errors:
- 14000000(internal server error)
- 14010003(resource not found)
*/
func (m *Method) GetResource(ctx context.Context, input *pb.GetResourceInput) (output *pb.ResourceInfo, err error) {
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

	// 用 ResourceID 取得 Resource 資訊
	getResourceInput := &common.GetResourceInput{
		ID: input.ID,
	}
	getResourceOutput, getResourceErr := storages.Use().GetResource(ctx, getResourceInput)
	if getResourceErr != nil {
		if e, ok := tkErr.IsError(getResourceErr); ok {
			switch e.Code() {
			case cnt.StorageResourceNotFoundErrCode:
				return &pb.ResourceInfo{}, tkErr.New(cCnt.GRPCResourceNotFoundErr)
			}
		}
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().GetResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getResourceInput),
		).Error(getResourceErr.Error())
		return &pb.ResourceInfo{}, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	output = m.storage2pb(&getResourceOutput.Resource)

	// 若 Resource Status 為 migrating，則需要取得搬移進度，並且更新至 transferring field
	if getResourceOutput.Resource.Status == resource.MigratingState {
		getResourceProgressInput := &pb.GetResourceInput{
			ID: input.ID,
		}
		getResourceProgressOutput, getResourceProgressErr := rds.GetResourceProgress(getResourceProgressInput, ctx)
		if getResourceProgressErr != nil {
			if e, ok := tkErr.IsError(getResourceProgressErr); ok {
				switch e.Code() {
				case cCnt.GRPCProgressNotFoundErrCode:
					// 若當前無上傳進度，則直接回傳
					return output, nil
				}
			}
			zap.L().With(
				zap.String(cnt.GRPC, "rds.GetResourceProgress(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", getResourceProgressInput),
			).Error(getResourceProgressErr.Error())
			return &pb.ResourceInfo{}, tkErr.New(cCnt.GRPCInternalServerErr)
		}
		output.TransferringType = getResourceProgressOutput.Type
		output.Transferring = getResourceProgressOutput.Data
	}
	return output, nil
}
