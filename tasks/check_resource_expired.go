package tasks

import (
	cnt "RemoteDispatchService/constants"
	"fmt"
	"time"

	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	MessageBody struct {
		Method string `json:"method"`
		Action string `json:"action"`
		Body   Body   `json:"body"`
	}
	Body struct {
		ResourceID string `json:"resourceId"`
	}
)

func CheckResourceExpired() (err error) {
	zap.L().Info(fmt.Sprintf("checking all of expiredAt at %s", time.Now().Format(time.RFC3339)))
	var (
		funcName  = tkUtils.NameOfFunction().Name()
		requestID = tracer.EmptyRequestID
	)
	ctx, f := tracer.StartWithContext(tracer.StartEntryContext(requestID), funcName)
	defer f(tracer.Attributes{
		"err": &err,
	})

	// 透過 ListResource gRPC function 取得所有已經到期的 Resources
	listResourcesInput := &pb.ListInput{
		Limit:  -1,
		Offset: 0,
		Where:  []string{fmt.Sprintf("%s<%s", cnt.DBWhereExpiredAt, time.Now().Format(time.RFC3339))},
	}
	listResourcesOutput, listResourcesErr := rds.ListResources(listResourcesInput, ctx)
	if listResourcesErr != nil {
		zap.L().With(
			zap.String(cnt.Task, "rds.ListResources(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listResourcesInput),
		).Error(listResourcesErr.Error())
		return
	}

	for _, resource := range listResourcesOutput.Data {
		deleteResourceInput := &pb.DeleteResourceInput{
			ID: resource.ID,
		}
		if deleteResourceErr := rds.DeleteResource(deleteResourceInput, ctx); deleteResourceErr != nil {
			if e, ok := tkErr.IsError(deleteResourceErr); ok {
				switch e.Code() {
				case cCnt.GRPCResourceIsMigratingErrCode:
					zap.L().Warn(fmt.Sprintf("Resource(%s) is migrating. it could not be deleted.", resource.ID))
					continue
				}
			}
			zap.L().With(
				zap.String(cnt.Task, "rds.DeleteResource(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("input", deleteResourceInput),
			).Error(deleteResourceErr.Error())
			continue
		}
	}
	return nil
}
