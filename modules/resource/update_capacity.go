package resource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/modules/rclone"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type UpdateCapacityInput struct {
	ResourceID string
	ProjectID  string
	RootPath   string
	Provider   string
	_          struct{}
}

/*
UpdateCapacity 呼叫 Rclone RCS API 取得指定目錄存取容量後
將其更新至資料庫的 Resource Extra 欄位中。

errors:
- 16000000(internal server error)
*/
func UpdateCapacity(ctx context.Context, input *UpdateCapacityInput) (err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})

	// 呼叫 Rclone RCS API 取得指定目錄的存取容量
	getCapacityInput := &rclone.GetCapacityInput{
		FS: fmt.Sprintf("%s:%s", input.Provider, filepath.Join(input.RootPath, input.ProjectID, "data", fmt.Sprintf("%s.data", input.ResourceID))),
	}
	resourceExtra := &Extra{}
	getCapacityOutput, getCapacityErr := rclone.GetCapacity(ctx, getCapacityInput)
	if getCapacityErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "rclone.GetCapacity(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getCapacityInput),
		).Error(getCapacityErr.Error())
		return tkErr.New(cnt.ModuleInternalServerErr)
	}

	// 轉換成 Resource Extra 欄位存取格式
	resourceExtra.Capacity = &Capacity{
		Bytes:    getCapacityOutput.Bytes,
		Count:    getCapacityOutput.Count,
		Sizeless: getCapacityOutput.Sizeless,
	}
	byteResourceExtra, marshalErr := json.Marshal(resourceExtra)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", resourceExtra),
		).Error(marshalErr.Error())
		return tkErr.New(cnt.ModuleInternalServerErr)
	}

	// 呼叫 UpdateResource gRPC 更新 Resource Capacity
	updateResourceInput := &pb.UpdateResourceInput{
		ID:    input.ResourceID,
		Extra: byteResourceExtra,
	}
	if _, updateResourceErr := rds.UpdateResource(updateResourceInput, ctx); updateResourceErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.UpdateResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", updateResourceInput),
		).Error(updateResourceErr.Error())
		return tkErr.New(cnt.ModuleInternalServerErr)
	}
	return nil
}
