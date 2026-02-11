package flavor

import (
	"RemoteDispatchService/storages"
	"RemoteDispatchService/storages/common"
	"RemoteDispatchService/storages/tables"
	"RemoteDispatchService/utility"
	"context"

	cnt "RemoteDispatchService/constants"

	"go.uber.org/zap"
	"golang.org/x/exp/slices"

	cCnt "github.com/Zillaforge/remotedispatchserviceclient/constants"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/mviper"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (m *Method) CreateFlavor(ctx context.Context, input *pb.FlavorInfo) (output *pb.FlavorInfo, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)
	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(
		tracer.Attributes{
			"input":  &input,
			"output": &output,
			"error":  &err,
		},
	)

	// check the provider is allow
	allowPS := mviper.GetStringSlice("RemoteDispatchService.scopes.allow_providers")
	if len(allowPS) > 0 {
		if !slices.Contains(allowPS, input.Provider) {
			err = tkErr.New(cCnt.GRPCFlavorProviderInvalidErr)
			zap.L().With(
				zap.String(cnt.RequestID, requestID),
				zap.Any("provider", input.Provider),
			).Error(err.Error())
			return
		}
	}

	createInput := &common.CreateFlavorInput{
		Flavor: tables.Flavor{
			ID:       input.ID,
			Name:     input.Name,
			MetaData: input.MetaData,
			Provider: input.Provider,
		},
	}
	createOutput, err := storages.Use().CreateFlavor(ctx, createInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.GRPC, "storages.Use().CreateFlavor(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", createInput),
		).Error(err.Error())
		return nil, tkErr.New(cCnt.GRPCInternalServerErr)
	}

	return m.storage2pb(&createOutput.Flavor), nil
}
