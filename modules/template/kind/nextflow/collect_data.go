package nextflow

import (
	"RemoteDispatchService/utility"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"

	cnt "RemoteDispatchService/constants"

	"go.uber.org/zap"
	"github.com/Zillaforge/remotedispatchserviceclient/pb"
	"github.com/Zillaforge/remotedispatchserviceclient/rds"
	tkErr "github.com/Zillaforge/toolkits/errors"
	"github.com/Zillaforge/toolkits/tracer"
	tkUtils "github.com/Zillaforge/toolkits/utilities"
)

func (n *Nextflow) CollectTemplateData(ctx context.Context) (output map[string]interface{}, err error) {
	var (
		funcName  = tkUtils.NameOfFunction().String()
		requestID = utility.MustGetContextRequestID(ctx)
	)

	ctx, f := tracer.StartWithContext(ctx, funcName)
	defer f(tracer.Attributes{
		"nextflow": &n,
		"output":   &output,
		"error":    &err,
	})

	// get the task detail info
	getTaskDetailInput := &pb.GetTaskInput{
		ID: n.TaskID,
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

	var partition string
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
	gpuNum := 0
	upperCaseMetaDataMap := make(map[string]interface{})
	for key, value := range metaDataMap {
		if key == "partition" {
			partition = value.(string)
		} else if key == "gpus_per_node" {
			if value, ok := value.(float64); ok && value > 0 {
				gpuNum = int(value)
			}
		} else {
			upperCaseMetaDataMap[strings.ToUpper(key)] = value
		}
	}
	upperCaseMetaDataMap[strings.ToUpper("gpus_per_node")] = gpuNum

	var beCreatedPaths []string
	beCreatedPaths = append(beCreatedPaths, n.formatJobOutputPath(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID))
	for _, v := range getTaskDetailOutput.TaskInfo.OutputMountPaths {
		// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/volumes/data
		localOutputPath := filepath.Join(n.formatJobOutputPath(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID), v)
		beCreatedPaths = append(beCreatedPaths, localOutputPath)
	}

	// cacheDirPath: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/cache
	cacheDirPath := fmt.Sprintf("NXF_SINGULARITY_CACHEDIR=%s", n.formatNextFlowSingularityCachedir(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID))
	getTaskDetailOutput.TaskInfo.Environments = append(getTaskDetailOutput.TaskInfo.Environments, cacheDirPath)
	// nextflowLogFilePath : /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/logs/debug.log
	nxfLogFilePath := fmt.Sprintf("NXF_LOG_FILE=%s", n.formatNextFlowLogFilePath(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID))
	getTaskDetailOutput.TaskInfo.Environments = append(getTaskDetailOutput.TaskInfo.Environments, nxfLogFilePath)

	var imageFilePath string
	for _, v := range getTaskDetailOutput.TaskResourceDetailInfos {
		switch v.ResourceInfo.Type {
		case cnt.ResourceTypeImage:
			// ex : /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/images/2a7a8d75-a107-4a2d-9aff-f98678e143db.image.tar
			imageFilePath = n.formatContainerImagePath(v.ResourceInfo.ProjectID, v.ResourceInfo.ID)
		}
	}
	// get the jobParameters from envs
	newENVs, paramsMap := n.extractJobParametersFromENVs(getTaskDetailOutput.TaskInfo.Environments)
	envs, _ := json.Marshal(newENVs)

	output = map[string]interface{}{
		// restfulTemplate key
		JobID: n.JobID,
		// 啟動process的job required 因此用最小設置及可
		NodesFix:                "1",
		CPUsPerTaskFix:          1,
		MemoryPerNodeFix:        1024,
		PartitionFix:            n.Partitions[rand.Intn(len(n.Partitions))],
		TresPerNodeFix:          "gres/gpu=0",
		CurrentWorkingDirectory: n.formatCurrentWorkingDirectory(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID),
		AgentUserGroup:          n.AgentUserGroup,
		StandardOutput:          n.formatStandardOutputPath(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID),
		Environment:             string(envs),
		SlurmOutputFolder:       strings.Join(beCreatedPaths, " "),
		NextflowConfig:          n.formatNextflowConfigPath(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID),
		NextflowScripts:         n.formatNextflowScriptsPath(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID),
		// customConifg Template key
		Executor:       "slurm",
		Partition:      partition,
		Container:      imageFilePath,
		RunOptions:     n.formatRunOptions(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID, getTaskDetailOutput.TaskResourceDetailInfos, getTaskDetailOutput.TaskInfo.OutputMountPaths),
		File:           n.formatTracerFilePath(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID),
		NextFlowOutput: n.formatNextFlowOutputPath(getTaskDetailOutput.TaskInfo.ProjectID, n.JobID),
		PreScript:      n.PreScript,
		BeforeScript:   "command -v module &> /dev/null && module load singularity",
	}
	for _, d := range []map[string]interface{}{upperCaseMetaDataMap, paramsMap} {
		for key, value := range d {
			output[key] = value
		}
	}
	return
}
