package tasks

import (
	cnt "RemoteDispatchService/constants"
	"fmt"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/memkvdb"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func SyncResources() (err error) {
	zap.L().Info(fmt.Sprintf("Syncing resources from database at %s", time.Now().Format(time.RFC3339)))
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// 將當前存在 memKVDB 的 Resources 儲存至 memKVDBResources map 變數中，並且以 Resource ID 為 Key，Value 為 false
	memKVDBResources := make(map[string]bool)
	for _, resourceID := range memkvdb.Keys() {
		memKVDBResources[resourceID] = false
	}

	// 取得資料庫所有的 Resources
	listResourcesInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
	}
	listResourcesOutput, listResourcesErr := rds.ListResources(listResourcesInput, ctx)
	if listResourcesErr != nil {
		zap.L().With(
			zap.String(cnt.Task, "rds.ListResources(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listResourcesInput),
		).Error(listResourcesErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}
	for _, resource := range listResourcesOutput.Data {
		// 若 Resource.ExpiredAt 不為 nil，則將其以 ID 為 Key，ExpiredAt 為 Value 儲存在 memkvdb
		if resource.ExpiredAt != nil {
			// 將還存在資料庫中的 Resources 在 memKVDBResources map 變數的值由 false 更改為 true
			memKVDBResources[resource.ID] = true

			if setStringErr := memkvdb.SetString(resource.ID, *resource.ExpiredAt); setStringErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "memkvdb.SetString(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.String("key", resource.ID),
					zap.String("value", *resource.ExpiredAt),
				).Error(setStringErr.Error())
			}
		}
		zap.L().Info(fmt.Sprintf("Synced resource %s", resource.ID))
	}

	// 若 exist 為 false 的表示該 Resource 已經不存在資料庫中，但是在 memKVDB 中存在
	// 此時需要將其清除
	for id, exist := range memKVDBResources {
		if !exist {
			if delErr := memkvdb.Del(id); delErr != nil {
				zap.L().With(
					zap.String(cnt.Module, "memkvdb.Del(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.String("key", id),
				).Error(delErr.Error())
			}
			zap.L().Info(fmt.Sprintf("Deleted resource %s in memkvdb", id))
		}
	}

	return nil
}
