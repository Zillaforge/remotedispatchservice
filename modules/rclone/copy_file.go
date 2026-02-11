package rclone

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/imroc/req/v3"
	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

type CopyFileInput struct {
	Host      string `json:"-"`
	SrcFS     string `json:"srcFs"`
	SrcRemote string `json:"srcRemote"`
	DstFS     string `json:"dstFs"`
	DstRemote string `json:"dstRemote"`
	Async     bool   `json:"_async"`
	_         struct{}
}

type CopyFileOutput struct {
	JobID int `json:"jobID"`
	_     struct{}
}

func CopyFile(ctx context.Context, input *CopyFileInput) (output *CopyFileOutput, err error) {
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

	byteCopyFileInput, marshalErr := json.Marshal(input)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}

	output = &CopyFileOutput{}
	client := req.C().SetBaseURL(fmt.Sprintf(_copyFileURL, input.Host))
	resp := client.Post().
		SetContentType("application/json").
		SetBodyBytes(byteCopyFileInput).
		SetRetryCount(5).
		SetRetryFixedInterval(5 * time.Second).
		Do(ctx)
	if doErr := resp.Into(output); doErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.Post().SetContentType(...).SetBodyBytes(...).SetRetryCount(...).SetRetryFixedInterval(...).Do().Into(...)"),
			zap.String(cnt.RequestID, requestID),
		).Error(doErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(doErr)
	}
	if resp.StatusCode != http.StatusOK {
		zap.L().With(
			zap.String(cnt.Module, "client.Post().SetContentType(...).SetBodyBytes(...).SetRetryCount(...).SetRetryFixedInterval(...).Do().Info(...)"),
			zap.String(cnt.RequestID, requestID),
		).Error(resp.String())
		return nil, tkErr.New(cnt.ModuleInternalServerErr)
	}
	return output, nil
}
