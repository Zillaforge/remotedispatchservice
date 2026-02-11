package resource

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
	"RemoteDispatchService/utility"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/exp/slices"
	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type (
	// CreateResourceInput ...
	CreateResourceInput struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Namespace   string  `json:"namespace"`
		Provider    string  `json:"provider" binding:"required"`
		Scheme      string  `json:"scheme" binding:"required"`
		Type        string  `json:"type" binding:"required"`
		URI         string  `json:"uri" binding:"required"`
		ProjectID   string  `json:"projectId" binding:"required"`
		UserID      string  `json:"userId" binding:"required"`
		ExpiredAt   *string `json:"expiredAt" binding:"timeformat=rfc3339,timeafter"`
		_           struct{}
	}

	// CreateResourceOutput ...
	CreateResourceOutput adminCom.ResourceInterface
)

// CreateResource 檢查 Namespace 的合法性，並透過 CreateResource gRPC Function 建立 Resource。
func CreateResource(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &CreateResourceInput{}
		output = (CreateResourceOutput)(&adminCom.Resource{})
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

	// 將 HTTP Request Body 參數結構化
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

	// 檢查 Namespace 合法性
	allowNS := mviper.GetStringSlice("RemoteDispatchService.scopes.allow_namespaces")
	if !slices.Contains(allowNS, input.Namespace) {
		err = tkErr.New(cnt.AdminAPINamespaceIsNotAllowedErr)
		statusCode = http.StatusForbidden
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	// 呼叫 CreateResource gRPC function 建立 Resource
	createResourceInput := &pb.ResourceInfo{
		Name:        input.Name,
		Description: input.Description,
		Namespace:   input.Namespace,
		ProjectID:   input.ProjectID,
		Provider:    input.Provider,
		Type:        input.Type,
		URI:         input.URI,
		UserID:      input.UserID,
		ExpiredAt:   input.ExpiredAt,
		Scheme:      input.Scheme,
	}
	createResourceOutput, createResourceErr := rds.CreateResource(createResourceInput, c)
	if createResourceErr != nil {
		if e, ok := tkErr.IsError(createResourceErr); ok {
			switch e.Code() {
			case cCnt.GRPCResourceNamespaceInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIResourceNamespaceInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceTypeInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIResourceTypeInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceSchemeInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIResourceSchemeInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceProviderInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIResourceProviderInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCProjectNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.AdminAPIProjectNotFoundErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.CreateResource(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createResourceInput),
		).Error(createResourceErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	output.ExtractByProto(c, createResourceOutput)
	utility.ResponseWithType(c, statusCode, output)
}
