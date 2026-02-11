package flavor

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/controllers/api"
	adminCom "RemoteDispatchService/controllers/api/admin/common"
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
	// ListFlavorsInput ...
	ListFlavorsInput struct {
		adminCom.Pagination
		Where []string `json:"where" form:"where"`
		_     struct{}
	}
	// ListFlavorsOutput ...
	ListFlavorsOutput struct {
		Flavors []adminCom.FlavorInterface `json:"flavors"`
		Total   int                        `json:"total"`
		_       struct{}
	}
)

// ListFlavors ...
func ListFlavors(c *gin.Context) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(c)

		input  = &ListFlavorsInput{}
		output = &ListFlavorsOutput{
			Flavors: []adminCom.FlavorInterface{},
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

	// call grpc ListFlavors
	listFlavorsInput := &pb.ListInput{
		Limit:  int32(input.Limit),
		Offset: int32(input.Offset),
		Where:  input.Where,
	}
	listFlavorsOutput, listFlavorsErr := rds.ListFlavors(listFlavorsInput, c)
	if listFlavorsErr != nil {
		if e, ok := tkErr.IsError(listFlavorsErr); ok {
			switch e.Code() {
			case cCnt.GRPCWhereBindingErrCode:
				statusCode = http.StatusBadRequest
				err = tkErr.New(cnt.ControllerWhereQueryInvalidErr)
				utility.ResponseWithType(c, statusCode, err)
				return
			}
		}
		zap.L().With(
			zap.String(cnt.Controller, "rds.ListFlavors(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", listFlavorsInput),
		).Error(listFlavorsErr.Error())
		statusCode = http.StatusInternalServerError
		err = tkErr.New(cnt.ControllerInternalServerErr)
		utility.ResponseWithType(c, statusCode, err)
		return
	}

	for _, data := range listFlavorsOutput.Data {
		f := &adminCom.Flavor{}
		f.ExtractByProto(data)
		output.Flavors = append(output.Flavors, f)
	}
	output.Total = int(listFlavorsOutput.Count)

	utility.ResponseWithType(c, statusCode, output)
}
