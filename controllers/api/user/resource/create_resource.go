package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	userCom "RemoteDispatchService/controllers/api/user/common"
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
	CreateResourceInput struct {
		Name        string  `json:"name" binding:"required"`
		Description string  `json:"description"`
		Namespace   string  `json:"-"`
		Provider    string  `json:"provider" binding:"required"`
		Scheme      string  `json:"scheme" binding:"required"`
		Type        string  `json:"type" binding:"required"`
		URI         string  `json:"uri" binding:"required"`
		ProjectID   string  `json:"-"`
		UserID      string  `json:"-"`
		ExpiredAt   *string `json:"expiredAt" binding:"timeformat=rfc3339,timeafter"`
		_           struct{}
	}

	CreateResourceOutput userCom.ResourceInterface
)

// CreateResource ...
func CreateResource(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &CreateResourceInput{
			ProjectID: c.GetString(cnt.CtxProjectID),
			Namespace: c.GetString(cnt.CtxNamespace),
			UserID:    c.GetString(cnt.CtxUserID),
		}
		output = (CreateResourceOutput)(&userCom.Resource{})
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
				err = tkErr.New(cnt.UserAPIResourceNamespaceInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceSchemeInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceSchemeInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceProviderInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceProviderInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCResourceTypeInvalidErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIResourceTypeInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			case cCnt.GRPCProjectNotFoundErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.UserAPIProjectNotFoundErr)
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
