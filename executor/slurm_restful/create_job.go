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

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
	"pegasus-cloud.com/aes/remotedispatchserviceclient/rds"
	tkErr "pegasus-cloud.com/aes/toolkits/errors"
	"pegasus-cloud.com/aes/toolkits/tracer"
	tkUtils "pegasus-cloud.com/aes/toolkits/utilities"
)

func (h Handler) CreateJob(ctx context.Context, input *common.CreateJobInput) (output *common.CreateJobOutput, err error) {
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
		return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
	}

	// get job command
	getJobTemplateInput := &getJobTemplateInput{
		JobID:      input.JobID,
		SkeletonID: input.SkeletonID,
		TaskID:     input.TaskID,
	}
	getJobTemplateOutput, err := h.getJobTemplate(ctx, getJobTemplateInput)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "h.getJobTemplate(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getJobTemplateInput", getJobTemplateInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
	}

	// get the RestfulTemplate and config
	data := &skeletonSource{}
	if err = json.Unmarshal(getJobTemplateOutput.Body, data); err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("getJobTemplateOutput.Body", string(getJobTemplateOutput.Body)),
		).Error(err.Error())
		return nil, err
	}

	getTaskInput := &pb.GetTaskInput{ID: input.TaskID}
	getTaskOutput, err := rds.GetTask(getTaskInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "client.GetTask(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("getTaskInput", getTaskInput),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
	}

	// if template type is nextflow scp the nfScripts to hpc
	if getJobTemplateOutput.Type == cnt.SkeletonTypeNextflow {
		// scp local NFScriptsFile to remote
		scpScriptsInput := &scpNFScriptsToRemote{
			//ex: des://14735dfa-5553-46cc-b4bd-405e711b223f/rnaseq-nf/
			NFScriptsFileURI: getTaskOutput.Command,
			//ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/efc2b423-39e8-11ef-8eb0-0800275aa132.job/scripts/
			RemotePath: h.formatRemoteScriptsPath(getTaskOutput.ProjectID, input.JobID),
		}
		if err = h.scpNFScriptsToRemote(ctx, scpScriptsInput); err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "h.scpNFScriptsToRemote(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("scpScriptsInput", scpScriptsInput),
			).Error(err.Error())
			return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
		}
		// scp the nextflow customConfig to remote
		writeConfigInput := &scpNFScriptsToRemote{
			CustomConfig: []byte(data.CustomConfig),
			//ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/efc2b423-39e8-11ef-8eb0-0800275aa132.job/scripts/efc2b423-39e8-11ef-8eb0-0800275aa132.conf
			RemotePath: h.formatRemoteCustomConfigPath(getTaskOutput.ProjectID, input.JobID),
		}
		if err = h.scpNFScriptsToRemote(ctx, writeConfigInput); err != nil {
			zap.L().With(
				zap.String(cnt.Executor, "h.scpNFScriptsToRemote(...)"),
				zap.String(cnt.RequestID, requestID),
				zap.Any("writeConfigInput", writeConfigInput),
			).Error(err.Error())
			return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
		}
	}

	//  replace the command
	if getJobTemplateOutput.Type == cnt.SkeletonTypeSingularity {
		data.RestfulTemplate.Script = fmt.Sprintf(data.RestfulTemplate.Script, getTaskOutput.Command)
	}

	// send create request
	createReq := &CreateJobBody{
		Job:    data.RestfulTemplate.Job,
		Script: data.RestfulTemplate.Script,
	}
	body, _, statusCode, err := h.createJob(getSlurmTokenOutput.Token, h.Username, createReq)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "h.createJob(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("getSlurmTokenOutput.Token", getSlurmTokenOutput.Token),
			zap.String("username", h.Username),
			zap.Any("reqBody", createReq),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
	}

	createJobOutput := &CreateJobOutput{}
	if err = json.Unmarshal(body, createJobOutput); err != nil {
		zap.L().With(
			zap.String(cnt.Executor, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.String("input", string(body)),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
	}

	if statusCode != http.StatusOK {
		if len(createJobOutput.Errors) != 0 {
			for _, e := range createJobOutput.Errors {
				errNum, ok := e["error_number"].(float64)
				if ok {
					switch errNum {
					case invalidGenericResourceSpecificationErrCode:
						return nil, tkErr.New(cnt.ExecutorInvalidGenericResourceSpecificationErr)
					}
				}
			}
		}
		err = fmt.Errorf("%d: %v", createJobOutput.Result.ErrorCode, createJobOutput.Errors)
		zap.L().With(
			zap.String(cnt.Executor, "statusCode != http.StatusCreated"),
			zap.String(cnt.RequestID, requestID),
			zap.String("getSlurmTokenOutput.Token", getSlurmTokenOutput.Token),
			zap.Any("reqBody", createReq),
			zap.Int("statusCode", statusCode),
		).Error(err.Error())
		return nil, tkErr.New(cnt.ExecutorInternalServerErr).WithInner(err)
	}

	output = &common.CreateJobOutput{
		JobID:   fmt.Sprintf("%d", createJobOutput.Result.JobID),
		Command: string(getJobTemplateOutput.Body),
	}

	return
}

//	curl --location --request DELETE '<Host>/slurm/<version>/job/submit \
//	     --header 'X-SLURM-USER-NAME: <username>' \
//	     --header 'X-SLURM-USER-TOKEN: <token>' \
//		 --header 'Content-Type: application/json' \
//		 --data-raw '{}'
func (h Handler) createJob(token string, username string, payload interface{}) (body []byte, header http.Header, status int, err error) {
	requestHeader := map[string]string{
		"X-SLURM-USER-NAME":  username,
		"X-SLURM-USER-TOKEN": token,
		"Content-Type":       "application/json",
	}
	return utility.SendRequestWithInsecure("POST", fmt.Sprintf("%s/slurm/%s/job/submit", h.Host, h.Version), requestHeader, payload)
}
