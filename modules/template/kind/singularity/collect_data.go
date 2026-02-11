package singularity

import (
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (s *Singularity) CollectTemplateData(ctx context.Context) (output map[string]interface{}, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"singularity": &s,
		"output":      &output,
		"error":       &err,
	})

	// get the task detail info
	getTaskDetailInput := &pb.GetTaskInput{
		ID: s.TaskID,
	}
	getTaskDetailOutput, err := rds.GetTaskDetail(getTaskDetailInput, ctx)
	if err != nil {
		zap.L().With(
			zap.String(cnt.Module, "rds.GetTaskDetail(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getTaskDetailInput),
		).Error(err.Error())
		return output, tkErr.New(cnt.ModuleInternalServerErr).WithInner(err)
	}

	var tresPerNode []string
	// unmarshal the flavor Metadata
	var metaDataMap map[string]interface{}
	if err = json.Unmarshal(getTaskDetailOutput.FlavorInfo.MetaData, &metaDataMap); err != nil {
		zap.L().With(
			zap.String(cnt.Module, "json.Unmarshal(...)"),
			zap.String(cnt.RequestID, requestID),
			zap.Any("input", getTaskDetailOutput.FlavorInfo.MetaData),
		).Error(err.Error())
		return output, tkErr.New(cnt.ModuleInternalServerErr).WithInner(err)
	}
	// 创建新 map，将所有 key 转换为大写
	upperCaseMetaDataMap := make(map[string]interface{})
	gpuNum := 0
	for key, value := range metaDataMap {
		if key == "gpus_per_node" {
			if value, ok := value.(float64); ok && value > 0 {
				gpuNum = int(value)
			}
		} else {
			upperCaseMetaDataMap[strings.ToUpper(key)] = value
		}
	}
	gpuRequest := fmt.Sprintf("gres/gpu=%d", int(gpuNum))
	tresPerNode = append(tresPerNode, gpuRequest)

	var imageFilePath string
	var datasetMountPaths []string
	for _, v := range getTaskDetailOutput.TaskResourceDetailInfos {
		switch v.ResourceInfo.Type {
		case cnt.ResourceTypeImage:
			// ex : /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/images/2a7a8d75-a107-4a2d-9aff-f98678e143db.sif
			imageFilePath = s.formatImageResourcePath(v.ResourceInfo.ProjectID, v.ResourceInfo.ID)
		case cnt.ResourceTypeDataset:
			datasetFolderPath := s.formatDatasetResourcePath(v.ResourceInfo.ProjectID, v.ResourceInfo.ID)
			// ex : /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/data/2a7a8d75-a107-4a2d-9aff-f98678e143db.data/:/mnt/data/
			if v.TaskResourceMountRelationInfo != nil {
				datasetMountPath := fmt.Sprintf("%s:%s", datasetFolderPath, *v.TaskResourceMountRelationInfo.MountPath)
				datasetMountPaths = append(datasetMountPaths, datasetMountPath)
			}
		}
	}

	var jobOutputMountPaths []string
	var beCreatedPaths []string
	beCreatedPaths = append(beCreatedPaths, s.formatJobOutputPath(getTaskDetailOutput.TaskInfo.ProjectID, s.JobID))
	for _, v := range getTaskDetailOutput.TaskInfo.OutputMountPaths {
		// ex: work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/volumes/data
		localOutputPath := filepath.Join(s.formatJobOutputPath(getTaskDetailOutput.TaskInfo.ProjectID, s.JobID), v)
		beCreatedPaths = append(beCreatedPaths, localOutputPath)
		// ex: work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/volumes/data:/data
		jobOutputMountPath := fmt.Sprintf("%s:%s", localOutputPath, v)
		jobOutputMountPaths = append(jobOutputMountPaths, jobOutputMountPath)
	}

	// get the jobParameters from envs
	newENVs, paramsMap := s.extractJobParametersFromENVs(getTaskDetailOutput.TaskInfo.Environments)
	envs, _ := json.Marshal(newENVs)
	output = map[string]interface{}{
		JobID:                   s.JobID,
		TresPerNode:             strings.Join(tresPerNode, ","),
		CurrentWorkingDirectory: s.formatCurrentWorkingDirectory(getTaskDetailOutput.TaskInfo.ProjectID, s.JobID),
		AgentUserGroup:          s.AgentUserGroup,
		StandardOutput:          s.formatStandardOutputPath(getTaskDetailOutput.TaskInfo.ProjectID, s.JobID),
		Environment:             string(envs),
		// ex: --bind /a/b/c/:/mnt/task/,/d/e/f/:/mnt/data/
		InputMountPaths:   strings.Join(datasetMountPaths, ","),
		OutputMountPaths:  strings.Join(jobOutputMountPaths, ","),
		SifFile:           imageFilePath,
		Command:           getTaskDetailOutput.TaskInfo.Command,
		SlurmOutputFolder: strings.Join(beCreatedPaths, " "),
		PreScript:         s.PreScript,
	}

	for _, d := range []map[string]interface{}{upperCaseMetaDataMap, paramsMap} {
		for key, value := range d {
			output[key] = value
		}
	}
	return
}
