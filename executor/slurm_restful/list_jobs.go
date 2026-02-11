package slurm_restful

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/executor/common"
	"RemoteDispatchService/utility"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/imroc/req/v3"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h Handler) ListJobs(ctx context.Context, input *common.ListJobsInput) (output *common.ListJobsOutput, err error) {
	var (
		funcName   = tkUtils.NameOfFunction().String()
		requestID  = utility.MustGetContextRequestID(ctx)
		statusCode = http.StatusCreated
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"input":      &input,
		"output":     &output,
		"statusCode": &statusCode,
		"error":      &err,
	})

	// get slurm token
	getSlurmTokenInput := &getSlurmTokenInput{}
	getSlurmTokenOutput, err := h.getSlurmTokenFromCache(ctx, getSlurmTokenInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "h.getSlurmTokenFromCache(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getSlurmTokenInput", getSlurmTokenInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr)
	}

	// send listJobs request

	getJobOutput := &GetJobOutput{}
	client := req.C().SetBaseURL(fmt.Sprintf("%s/slurmdb/%s/jobs", h.Host, h.Version)).SetTimeout(time.Duration(h.Timeout) * time.Second)
	resp := client.Get().
		SetHeaders(map[string]string{
			"X-SLURM-USER-NAME":  h.Username,
			"X-SLURM-USER-TOKEN": getSlurmTokenOutput.Token,
		}).
		SetRetryCount(5).
		SetRetryFixedInterval(5 * time.Second).
		Do(ctx)
	if intoErr := resp.Into(getJobOutput); intoErr != nil {
		zap.L().With(
			zap.String(cnt.Module, "client.Get().SetRetryCount(...).SetRetryFixedInterval(...).Do().Into(...)"),
			zap.String(cnt.RequestID, requestID),
		).Error(intoErr.Error())
		return nil, tkErr.New(cnt.ModuleInternalServerErr).WithInner(intoErr)
	}
	if resp.StatusCode != http.StatusOK {
		zap.L().With(
			zap.String(cnt.Module, "client.Get().SetRetryCount(...).SetRetryFixedInterval(...).Do().Into(...)"),
			zap.String(cnt.RequestID, requestID),
		).Error(resp.String())
		return nil, tkErr.New(cnt.RcloneModuleResponseStatusCodeIsNotOKErr)
	}

	// return output
	output = &common.ListJobsOutput{}
	for _, jobInfo := range getJobOutput.Jobs {
		output.Jobs = append(output.Jobs, common.Job{
			JobID:   strconv.Itoa(jobInfo.JobID),
			JobName: jobInfo.JobName,
			JobStatus: func() string {
				if len(jobInfo.JobState.Current) == 0 {
					return ""
				}
				return strings.ToLower(jobInfo.JobState.Current[0])
			}(),
			StartTime: func() string {
				return time.Unix(jobInfo.JobTime.Start, 0).Format(time.RFC3339)
			}(),
			EndTime: func() string {
				return time.Unix(jobInfo.JobTime.End, 0).Format(time.RFC3339)
			}(),
		})
	}

	return
}
