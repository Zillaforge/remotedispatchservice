package slurm_restful

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/executor/common"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"go.uber.org/zap"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (h Handler) DeleteJob(ctx context.Context, input *common.DeleteJobInput) (output *common.DeleteJobOutput, err error) {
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

	// send delete request
	body, _, statusCode, err := h.deleteJob(getSlurmTokenOutput.Token, h.Username, input.JobID)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "h.deleteJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("getSlurmTokenOutput.Token", getSlurmTokenOutput.Token),
			zap.String("username", h.Username),
			zap.Int("JobID", input.JobID),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr)
	}
	deleteJobOutput := &DeleteJobOutput{}
	err = json.Unmarshal(body, deleteJobOutput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("input", string(body)),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr)
	}
	if statusCode != http.StatusOK {
		err = fmt.Errorf(string(body))
		zap.L().With(
			zap.String(cnt.Executor, "statusCode != http.StatusOK"),
			zap.String(cnt.RequestID, requestID),
			zap.String("getSlurmTokenOutput.Token", getSlurmTokenOutput.Token),
			zap.Int("JobID", input.JobID),
			zap.Int("statusCode", statusCode),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr)
	}

	return
}

//	curl --location --request DELETE '<Host>/slurm/<version>/job/<job-id>' \
//	     --header 'X-SLURM-USER-NAME: <username>' \
//	     --header 'X-SLURM-USER-TOKEN: <token>'
func (h Handler) deleteJob(token string, username string, jobID int) (body []byte, header http.Header, status int, err error) {
	requestHeader := map[string]string{
		"X-SLURM-USER-NAME":  username,
		"X-SLURM-USER-TOKEN": token,
	}
	return utility.SendRequestWithInsecure("DELETE", fmt.Sprintf("%s/slurm/%s/job/%d", h.Host, h.Version, jobID), requestHeader, nil)
}
