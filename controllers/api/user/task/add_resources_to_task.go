package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	userCom "RemoteDispatchService/controllers/api/user/common"
	"RemoteDispatchService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// AddResourcesToTaskInput ...
	AddResourcesToTaskInput struct {
		MountPaths []userCom.MountPath `json:"mountPaths"`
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
				err = tkErr.New(cnt.UserAPIResourceNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceIsNotReadyErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceIsNotReadyErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationNamespaceIsNotTheSameAsErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPINamespaceIsNotTheSameAsErr, "task", "resource")
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationProviderIsNotTheSameAsErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIProviderIsNotTheSameAsErr, "task", "resource")
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationCreatorIsNotTheSameAsErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPICreatorIsNotTheSameAsErr, "task", "resource")
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationDuplicateResourceDetectedErrCode:
				// 為了將錯誤的 Resource ID 回傳，因此直接使用 grpc error
				statusCode = http.StatusBadRequest
				err = e
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationDirectoryIsAlreadyMountedErrCode:
				// 為了將錯誤的 Mount Path 回傳，因此直接使用 grpc error
				statusCode = http.StatusBadRequest
				err = e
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
	utility.ResponseWithType(c, statusCode, nil)
}
