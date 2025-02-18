package tasks

import (
	cnt "RemoteDispatchService/constants"
	dpCom "RemoteDispatchService/modules/dispatch/common"
	resMod "RemoteDispatchService/modules/resource"
	"fmt"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func SyncCapacities() (err error) {
	zap.L().Info(fmt.Sprintf("Syncing resource capacities from rclone remote control server at %s", time.Now().Format(time.RFC3339)))
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// 呼叫 ListResources gRPC 從資料庫中取得所有的 Resources
	listResourcesInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
	}
	listResourcesOutput, listResourcesErr := rds.ListResources(listResourcesInput, ctx)
	if listResourcesErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListResources(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listResourcesInput),
		).Error(listResourcesErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}

	// 依序取得 Resource 的 Provider 並且更新資料庫中 Resource 資料表的 Extra 欄位
	for _, resource := range listResourcesOutput.Data {
		var rootPath string
		switch provider := dpCom.GetProvider(resource.Provider).(type) {
		case *dpCom.SFTP:
			rootPath = provider.Path
		}

		switch resource.Type {
		case cnt.ResourceTypeDataset:
			// 透過 Rclone RCS API 取得指定目錄的容量後，更新資料庫
			updateCapacityInput := &resMod.UpdateCapacityInput{
				ResourceID: resource.ID,
				ProjectID:  resource.ProjectID,
				RootPath:   rootPath,
				Provider:   resource.Provider,
			}
			if updateCapacityErr := resMod.UpdateCapacity(ctx, updateCapacityInput); updateCapacityErr != nil {
				zap.L().With(
					zap.String(cnt.Controller, "resMod.UpdateCapacity(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.Any("input", updateCapacityInput),
				).Error(updateCapacityErr.Error())
				return tkErr.New(cnt.TaskInternalServerErr)
			}
		case cnt.ResourceTypeImage:
			// 因為 Image 容量在原先 RDS 端搬移前才能取得，搬移成功後則會將其檔案刪除
			// 因此無法在後續定期更新 Image 容量
			continue
		}
	}
	return nil
}
