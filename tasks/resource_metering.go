package tasks

import (
	cnt "RemoteDispatchService/constants"
	fsmRes "RemoteDispatchService/modules/fsmhandler/resource"
	resMod "RemoteDispatchService/modules/resource"
	"encoding/json"
	"fmt"
	"time"

	"go.uber.org/zap"
	"pegasus-cloud.com/aes/meteringtoolkits/metering"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/mviper"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func ResourceMetering() (err error) {
	current := time.Now()
	zap.L().Info(fmt.Sprintf("calculating all of jobs at %s", current.Format(time.RFC3339)))
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// 計算使用量並產生費用
	listResourcesInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
	}
	listResourcesOutput, listResourcesErr := rds.ListResources(listResourcesInput, ctx)
	if listResourcesErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListJobs(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listResourcesInput),
		).Error(listResourcesErr.Error())
		return tkErr.New(cnt.TaskInternalServerErr)
	}
	for _, resource := range listResourcesOutput.Data {
		if resource.Status == fsmRes.FinishedState {
			// 發送用量資料到 Metering Service
			publishInput := &metering.PublishInput{
				Exchange:   mviper.GetString("RemoteDispatchServiceScheduler.tasks.resource_metering.metering_service.exchange"),
				RoutingKey: mviper.GetString("RemoteDispatchServiceScheduler.tasks.resource_metering.metering_service.routing_key"),
				Body: metering.PublishBody{
					AvailabilityDistrict: mviper.GetString("RemoteDispatchService.scopes.availability_district"),
					Service:              cnt.Name,
					ProjectID:            resource.ProjectID,
					UserID:               resource.UserID,
					ResourceType:         resource.Type,
					ResourceID:           resource.ID,
					ResourceName:         resource.Name,
					RecordTime:           current,
					StartTime:            current,
					EndTime:              current,
					Extra: func(input []byte) (output map[string]interface{}) {
						output = map[string]interface{}{
							"provider": resource.Provider,
						}
						json.Unmarshal(input, &output)
						return output
					}(resource.Extra),
				},
			}

			// 計算使用量
			extra := &resMod.Extra{}
			if unmarshalErr := json.Unmarshal(resource.Extra, extra); unmarshalErr != nil {
				zap.L().With(
					zap.String(cnt.Task, "json.Unmarshal(...)"),
					zap.String(cnt.RequestID, requestID),
					zap.String("data", string(resource.Extra)),
				).Error(unmarshalErr.Error())
				continue
			}
			publishInput.Body.Value = uint64(extra.Capacity.Bytes)
			publishInput.Body.Unit = metering.ByteUnit

			if extra.Capacity.Bytes != 0 {
				if publishErr := metering.Publish(ctx, publishInput); publishErr != nil {
					zap.L().With(
						zap.String(cnt.Task, "metering.Publish(...)"),
						zap.String(cnt.RequestID, requestID),
						zap.Any("input", publishInput),
					).Error(publishErr.Error())
					continue
				}
			}
		}
	}
	return nil
}
