package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
	"RemoteDispatchService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	cCnt "pegasus-cloud.com/aes/remotedispatchserviceclient/constants"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type (
	// AddResourcesToTaskInput ...
	AddResourcesToTaskInput struct {
		MountPaths []adminCom.MountPath `json:"mountPaths"`
		_          struct{}
	}

	// AddResourcesToTaskOutput ...
	AddResourcesToTaskOutput struct {
		_ struct{}
	}
)

// AddResourcesToTask ...
func AddResourcesToTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &AddResourcesToTaskInput{}
		output = &AddResourcesToTaskOutput{}
		err    error

		statusCode int = http.StatusNoContent
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"error":      &err,
		"statusCode": &statusCode,
	})

	if shouldBindJSONErr := c.ShouldBindJSON(input); shouldBindJSONErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindJSON(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindJSONErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindJSONErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	addResourcesToTaskInput := &pb.AddResourcesToTaskInput{TaskID: c.GetString(cnt.ParamTaskID)}
	for _, mountPath := range input.MountPaths {
		addResourcesToTaskInput.TaskResourceMountRelationInfo = append(addResourcesToTaskInput.TaskResourceMountRelationInfo, &pb.TaskResourceMountRelationInfo{
			ResourceID: mountPath.ResourceID,
			MountPath:  mountPath.Path,
		})
	}
	if addResourcesToTaskErr := rds.AddResourcesToTask(addResourcesToTaskInput, c); addResourcesToTaskErr != nil {
		if e, ok := tkErr.IsError(addResourcesToTaskErr); ok {
			switch e.Code() {
			case cCnt.GRPCResourceNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.AdminAPIResourceNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceIsNotReadyErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIResourceIsNotReadyErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationNamespaceIsNotTheSameAsErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPINamespaceIsNotTheSameAsErr, "task", "resource")
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationProviderIsNotTheSameAsErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIProviderIsNotTheSameAsErr, "task", "resource")
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationCreatorIsNotTheSameAsErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPICreatorIsNotTheSameAsErr, "task", "resource")
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.AddResourcesToTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", addResourcesToTaskErr),
		).Error(addResourcesToTaskErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}
}
