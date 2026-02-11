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

type PurgeInput struct {
	Host   string `json:"-"`
	FS     string `json:"fs"`
	Remote string `json:"remote"`
	Async  bool   `json:"_async"`
	_      struct{}
}

type PurgeOutput struct {
	JobID int `json:"jobID"`
	_     struct{}
}

/*
Purge 呼叫 Rclone RCS operations/purge API 刪除 Remote 端指定的目錄。

errors:
- 16000000(internal server error)
- 16040000(status code of response is not OK)
*/
func Purge(ctx context.Context, input *PurgeInput) (output *PurgeOutput, err error) {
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
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(marshalErr)
	}

	output = &PurgeOutput{}
	client := req.C().SetBaseURL(fmt.Sprintf(_purgeURL, input.Host))
	resp := client.Post().
		SetContentType("application/json").
		SetBodyBytes(byteSyncInput).
		SetRetryCount(5).
		SetRetryFixedInterval(5 * time.Second).
		Do()
	if intoErr := resp.Into(output); intoErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.Post().SetContentType(...).SetBodyBytes(...).SetRetryCount(...).SetRetryFixedInterval(...).Do().Into(...)"),
			zap.String(cnt.RequestID, requestID),
		).Error(intoErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(intoErr)
	}
	if resp.StatusCode != http.StatusOK {
		zap.L().With(
			zap.String(cnt.Module, "client.Post().SetContentType(...).SetBodyBytes(...).SetRetryCount(...).SetRetryFixedInterval(...).Do().Into(...)"),
			zap.String(cnt.RequestID, requestID),
		).Error(resp.String())
		return nil, tkErr.New(cnt.RcloneModuleResponseStatusCodeIsNotOKErr)
	}
	return output, nil
}
