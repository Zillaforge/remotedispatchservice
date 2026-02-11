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

type GetCoreStatsInput struct {
	Host  string `json:"-"`
	Group string `json:"group"`
	_     struct{}
}

type GetCoreStatsOutput struct {
	Bytes        int                  `json:"bytes"`
	Transferring []TransferringStruct `json:"transferring"`
	_            struct{}
}

type TransferringStruct struct {
	Bytes      int     `json:"bytes"`
	Name       string  `json:"name"`
	Percentage int     `json:"percentage"`
	Size       int     `json:"size"`
	Speed      float32 `json:"speed"`
	SpeedAvg   float32 `json:"speedAvg"`
	_          struct{}
}

/*
GetCoreStats 呼叫 Rclone RCS core/stats API 取得當前搬遷進度。

errors:
- 16000000(internal server error)
- 16040000(status code of response is not OK)
*/
func GetCoreStats(ctx context.Context, input *GetCoreStatsInput) (output *GetCoreStatsOutput, err error) {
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

	output = &GetCoreStatsOutput{}
	client := req.C().SetBaseURL(fmt.Sprintf(_getStateURL, input.Host))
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
