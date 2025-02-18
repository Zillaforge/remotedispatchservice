package slurm_restful

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/executor/common"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (h Handler) GetJob(ctx context.Context, input *common.GetJobInput) (output *common.GetJobOutput, err error) {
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

	// send getJob request
	body, _, statusCode, err := h.getJob(getSlurmTokenOutput.Token, h.Username, input.JobID)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "h.getJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("getSlurmTokenOutput.Token", getSlurmTokenOutput.Token),
			zap.String("username", h.Username),
			zap.Int("JobID", input.JobID),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr)
	}

	getJobOutput := &GetJobOutput{}
	err = json.Unmarshal(body, getJobOutput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("input", string(body)),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr)
	}

	if statusCode != http.StatusOK {
		err = fmt.Errorf("%v", getJobOutput.Errors)
		zap.L().With(
			zap.String(cnt.Executor, "statusCode != http.StatusCreated"),
			zap.String(cnt.RequestID, requestID),
			zap.String("getSlurmTokenOutput.Token", getSlurmTokenOutput.Token),
			zap.Int("input.JobID", input.JobID),
			zap.Int("statusCode", statusCode),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr)
	}

	if len(getJobOutput.Jobs) == 0 {
		err = tkErr.New(cnt.ExecutorJobNotFoundErr)
		zap.L().With(
			zap.String(cnt.Executor, "len(getJobOutput.Jobs)==0"),
			zap.String(cnt.RequestID, requestID),
			zap.String("getSlurmTokenOutput.Token", getSlurmTokenOutput.Token),
			zap.Int("input.JobID", input.JobID),
		).Error(err.Error())
		return nil, err
	}
	jobInfo := getJobOutput.Jobs[0]

	// return output
	output = &common.GetJobOutput{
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
	}

	return
}

//	curl --location --request GET '<Host>/slurmdb/<version>/job/<job-id>' \
//	     --header 'X-SLURM-USER-NAME: <username>' \
//	     --header 'X-SLURM-USER-TOKEN: <token>'
func (h Handler) getJob(token string, username string, jobID int) (body []byte, header http.Header, status int, err error) {
	requestHeader := map[string]string{
		"X-SLURM-USER-NAME":  username,
		"X-SLURM-USER-TOKEN": token,
	}
	return utility.SendRequestWithInsecure("GET", fmt.Sprintf("%s/slurmdb/%s/job/%d", h.Host, h.Version, jobID), requestHeader, nil)
}
