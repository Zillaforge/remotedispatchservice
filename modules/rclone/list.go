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
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

type ListInput struct {
	Remote string `json:"remote"`
	FS     string `json:"fs"`
	_      struct{}
}

type ListOutput struct {
	Entities []Entity `json:"list"`
	_        struct{}
}

type Entity struct {
	Name string `json:"Name"`
	_    struct{}
}

/*
List 呼叫 Rclone RCS operations/list API 取得指定目錄的物件，包含目錄與檔案

errors:
- 16000000(internal server error)
- 16040000(status code of response is not OK)
*/
func List(ctx context.Context, input *ListInput) (output *ListOutput, err error) {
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

	byteListInput, marshalErr := json.Marshal(input)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(marshalErr)
	}

	output = &ListOutput{}
	client := req.C().SetBaseURL(fmt.Sprintf(_listURL, GetRandHost()))
	resp := client.Post().
		SetContentType("application/json").
		SetBodyBytes(byteListInput).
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
