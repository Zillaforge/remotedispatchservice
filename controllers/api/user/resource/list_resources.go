package task

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	userCom "RemoteDispatchService/controllers/api/user/common"
	"RemoteDispatchService/utility"
	"fmt"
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
	// ListResourcesInput ...
	ListResourcesInput struct {
		userCom.Pagination
		ProjectID string   `json:"-"`
		UserID    string   `json:"-"`
		Namespace string   `json:"-"`
		Where     []string `json:"where" form:"where"`
	}
	// ListResourcesOutput ...
	ListResourcesOutput struct {
		Resources []userCom.ResourceInterface `json:"resources"`
		Total     int                         `json:"total"`
	}
)

// ListResources ...
func ListResources(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input = &ListResourcesInput{
			ProjectID: c.GetString(cnt.CtxProjectID),
			UserID:    c.GetString(cnt.CtxUserID),
			Namespace: c.GetString(cnt.CtxNamespace),
		}
		output = &ListResourcesOutput{
			Resources: []userCom.ResourceInterface{},
		}
		err error

		statusCode int = http.StatusOK
	)

	f := tracer.StartWithGinContext(c, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"error":      &err,
		"statusCode": &statusCode,
	})

	if shouldBindQueryErr := c.ShouldBindQuery(input); shouldBindQueryErr != nil {
		zap.L().With(
			zap.String(cnt.Controller, "c.ShouldBindQuery(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("obj", input),
		).Error(shouldBindQueryErr.Error())
		statusCode = http.StatusBadRequest
		err = api.Malformed(shouldBindQueryErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	// 帶入 ProjectID 與 Namespace 作為篩選條件
	input.Where = append(input.Where,
		fmt.Sprintf("%s=%s", cnt.DBWhereProjectID, input.ProjectID),
		fmt.Sprintf("%s=%s", cnt.DBWhereNamespace, input.Namespace),
	)
	if c.GetString(cnt.CtxTenantRole) == cnt.TenantMember.String() {
		input.Where = append(input.Where, fmt.Sprintf("%s=%s", cnt.DBWhereUserID, input.UserID))
	}

	// call grpc ListResources
	listResourcesInput := &pb.ListInput{
		Limit:  int32(input.Limit),
		Offset: int32(input.Offset),
		Where:  input.Where,
	}
	listResourcesOutput, listResourcesErr := rds.ListResources(listResourcesInput, c)
	if listResourcesErr != nil {
		if e, ok := tkErr.IsError(listResourcesErr); ok {
			switch e.Code() {
			case cCnt.GRPCWhereBindingErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.ControllerWhereQueryInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListResources(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listResourcesInput),
		).Error(listResourcesErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	for _, data := range listResourcesOutput.Data {
		r := &userCom.Resource{}
		r.ExtractByProto(c, data)
		output.Resources = append(output.Resources, r)
	}
	output.Total = int(listResourcesOutput.Count)
	utility.ResponseWithType(c, statusCode, output)
}
