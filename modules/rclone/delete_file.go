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

type DeleteFileInput struct {
	Host   string `json:"-"`
	FS     string `json:"fs"`
	Remote string `json:"remote"`
	Async  bool   `json:"_async"`
	_      struct{}
}

type DeleteFileOutput struct {
	JobID int `json:"jobID"`
	_     struct{}
}

/*
DeleteFile 呼叫 Rclone RCS operations/deletefile 刪除 Remote 端指定的檔案。

errors:
- 16000000(internal server error)
- 16040000(status code of response is not OK)
*/
func DeleteFile(ctx context.Context, input *DeleteFileInput) (output *DeleteFileOutput, err error) {
	var (
		requestID = utility.MustGetContextRequestID(ctx)
	)
	_, f := tracer.StartWithContext(
		ctx,
		tkUtils.NameOfFunction().String(),
	)
	defer f(tracer.Attributes{
		"input": &input,
		"err":   &err,
	})

	byteDeleteFileInput, marshalErr := json.Marshal(input)
	if marshalErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Marshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", input),
		).Error(marshalErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(marshalErr)
	}

	output = &DeleteFileOutput{}
	client := req.C().SetBaseURL(fmt.Sprintf(_deleteFileURL, input.Host))
	resp := client.Post().
		SetContentType("application/json").
		SetBodyBytes(byteDeleteFileInput).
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
