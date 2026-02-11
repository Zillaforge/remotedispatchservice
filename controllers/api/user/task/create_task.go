package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	userCom "RemoteDispatchService/controllers/api/user/common"
	"RemoteDispatchService/utility"
	"fmt"
	"net/http"
	"strings"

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
	CreateTaskInput struct {
		Name             string              `json:"name" binding:"required"`
		Command          string              `json:"command"  binding:"required"`
		Description      string              `json:"description"`
		Environments     []string            `json:"environments"`
		FlavorID         string              `json:"flavorId" binding:"required"`
		Namespace        string              `json:"-"`
		OutputMountPaths []string            `json:"outputMountPaths"`
		Provider         string              `json:"provider" binding:"required"`
		ProjectID        string              `json:"-"`
		SkeletonType     string              `json:"skeletonType" binding:"required"`
		UserID           string              `json:"-"`
		Webhook          string              `json:"webhook"`
		MountPaths       []userCom.MountPath `json:"mountPaths"`
		_                struct{}
	}

	CreateTaskOutput userCom.TaskInterface
)

// CreateTask ...
func CreateTask(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &CreateTaskInput{
			ProjectID: c.GetString(cnt.CtxProjectID),
			Namespace: c.GetString(cnt.CtxNamespace),
			UserID:    c.GetString(cnt.CtxUserID),
		}
		output = (CreateTaskOutput)(&userCom.Task{})
		err    error

		statusCode int = http.StatusCreated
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

	// convert Skeleton Type with ID
	skeletonWhereCondition := fmt.Sprintf("type=%s", strings.ToLower(input.SkeletonType))
	listSkeletonsInput := &pb.ListInput{Where: []string{skeletonWhereCondition}}
	listSkeletonsOutput, listSkeletonsErr := rds.ListSkeletons(listSkeletonsInput, c)
	if listSkeletonsErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListSkeletons(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listSkeletonsInput),
		).Error(listSkeletonsErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}
	if len(listSkeletonsOutput.Data) == 0 {
		err = tkErr.New(cnt.UserAPISkeletonNotFoundErr)
		zap.L().With(
			zap.String(cnt.Controller, "skeleton not found"),
			zap.String(cnt.RequestID, requestID),
		).Error(err.Error())
		statusCode = http.StatusBadRequest
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	// 建立 Task
	createTaskInput := &pb.TaskInfo{
		Name:             input.Name,
		Command:          input.Command,
		Description:      input.Description,
		Environments:     input.Environments,
		FlavorID:         input.FlavorID,
		Namespace:        input.Namespace,
		OutputMountPaths: input.OutputMountPaths,
		Provider:         input.Provider,
		ProjectID:        input.ProjectID,
		SkeletonID:       listSkeletonsOutput.Data[0].ID,
		UserID:           input.UserID,
		Webhook:          input.Webhook,
	}
	for _, mountPath := range input.MountPaths {
		createTaskInput.TaskResourceMountRelationInfo = append(createTaskInput.TaskResourceMountRelationInfo, &pb.TaskResourceMountRelationInfo{
			ResourceID: mountPath.ResourceID,
			MountPath:  mountPath.Path,
		})
	}
	createTaskOutput, createTaskErr := rds.CreateTask(createTaskInput, c)
	if createTaskErr != nil {
		if e, ok := tkErr.IsError(createTaskErr); ok {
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
			case cCnt.GRPCFlavorNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.UserAPIFlavorNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCSkeletonNotFoundErrCode:
				statusCode = http.StatusNotFound
				err = tkErr.New(cnt.UserAPISkeletonNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskNamespaceInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPITaskNamespaceInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskProviderInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPITaskProviderInvalidErr)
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
			case cCnt.GRPCTaskOutputMountPathsNeedAbsolutePathErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPITaskOutputMountPathsNeedAbsolutePathErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCProjectNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIProjectNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskMissingImageTypeResourceErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPITaskMissingImageTypeResourceErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCTaskResourceMountRelationCreatorIsNotTheSameAsErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPICreatorIsNotTheSameAsErr, "task", "resource")
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceSchemeInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceSchemeInvalidErr)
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
			zap.String(cnt.Controller, "rds.CreateTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createTaskInput),
		).Error(createTaskErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(c, createTaskOutput)
	utility.ResponseWithType(c, statusCode, output)
}
