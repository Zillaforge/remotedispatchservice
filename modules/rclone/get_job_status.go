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

type GetJobStatusInput struct {
	Host  string `json:"-"`
	JobID int    `json:"jobid"`
	_     struct{}
}

type GetJobStatusOutput struct {
	Finished bool `json:"finished"`
	_        struct{}
}

/*
GetJobStatus 呼叫 Rclone RCS job/status API 取得當前搬遷任務是否完成。

errors:
- 16000000(internal server error)
- 16040000(status code of response is not OK)
*/
func GetJobStatus(ctx context.Context, input *GetJobStatusInput) (output *GetJobStatusOutput, err error) {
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

	output = &GetJobStatusOutput{}
	client := req.C().SetBaseURL(fmt.Sprintf(_jobStatusURL, input.Host))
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
