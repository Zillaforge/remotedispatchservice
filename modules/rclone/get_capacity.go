package rclone

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/imroc/req/v3"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type GetCapacityInput struct {
	FS string `json:"fs"`
	_  struct{}
}

type GetCapacityOutput struct {
	Bytes    int `json:"bytes"`
	Count    int `json:"count"`
	Sizeless int `json:"sizeless"`
	_        struct{}
}

func GetCapacity(ctx context.Context, input *GetCapacityInput) (output *GetCapacityOutput, err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	_, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input":  &input,
		"output": &output,
		"err":    &err,
	})

	byteSyncInput, marshalErr := json.Marshal(input)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}

	output = &GetCapacityOutput{}
	client := req.C().SetBaseURL(fmt.Sprintf(_getCapacityURL, GetRandHost()))
	if infoErr := client.Post().
		SetContentType("application/json").
		SetBodyBytes(byteSyncInput).
		SetRetryCount(5).
		SetRetryFixedInterval(5 * time.Second).
		Do().Into(output); infoErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.Post().Do().Into(...)"),
			zap.String(cnt.RequestID, requestID),
		).Error(infoErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(infoErr)
	}
	return output, nil
}
