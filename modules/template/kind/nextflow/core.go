package nextflow

import (
	cnt "RemoteDispatchService/constants"
	"fmt"
	"path/filepath"
	"strings"

	"pegasus-cloud.com/aes/remotedispatchserviceclient/pb"
)

const (
	templateName = "nextflow"

	// template restfulTemplate key
	JobID                   = "JOB_ID"
	NodesFix                = "NODES_FIX"
	CPUsPerTaskFix          = "CPUS_PER_TASK_FIX"
	MemoryPerNodeFix        = "MEMORY_PER_NODE_FIX"
	CurrentWorkingDirectory = "CURRENT_WORKING_DIRECTORY"
	AgentUserGroup          = "AGENT_USER_GROUP"
	Partition               = "PARTITION"
	PartitionFix            = "PARTITION_FIX"
	StandardOutput          = "STANDARD_OUTPUT"
	Environment             = "ENVIRONMENT"
	SlurmOutputFolder       = "SLURM_OUTPUT_FOLDER"
	NextflowConfig          = "NEXTFLOW_CONFIG"
	NextflowScripts         = "NEXTFLOW_SCRIPTS"
	TresPerNodeFix          = "TRES_PER_NODE_FIX"

	// template customConfig key
	Executor       = "EXECUTOR"
	Queue          = "QUEUE"
	Container      = "CONTAINER"
	ClusterOptions = "CLUSTER_OPTIONS"
	RunOptions     = "RUN_OPTIONS"
	File           = "FILE"
	NextFlowOutput = "NEXTFlOW_OUTPUT"
	PreScript      = "PRE_SCRIPT"
	TasksPerNode   = "TASKS_PER_NODE"
	TimeLimit      = "TIME_LIMIT"
	Tasks          = "TASKS"
	BeforeScript   = "BEFORE_SCRIPT"
)

type Nextflow struct {
	JobID            string
	TaskID           string
	Partitions       []string
	ProviderWorkPath string
	AgentUserGroup   string
	AgentUsername    string
	PreScript        string
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/scripts
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/scripts
func (n *Nextflow) formatCurrentWorkingDirectory(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "scripts")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/scripts/work
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/scripts/work
func (n *Nextflow) formatWorkingDirectory(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "scripts", "work")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/logs/<slurm_job_id>.out
// ex:  /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/efc2b423-39e8-11ef-8eb0-0800275aa132.job/logs/401.out
func (n *Nextflow) formatStandardOutputPath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "logs", "%j.out")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/volumes
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/volumes
func (n *Nextflow) formatJobOutputPath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "volumes")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/scripts/<job_id>.conf
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/scripts/f07e5531-39ea-11ef-8eb0-0800275aa132.conf
func (n *Nextflow) formatNextflowConfigPath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)
	nextFlowConfigName := fmt.Sprintf("%s.conf", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "scripts", nextFlowConfigName)
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/scripts
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/scripts
func (n *Nextflow) formatNextflowScriptsPath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "scripts")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/cache
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/cache
func (n *Nextflow) formatNextFlowSingularityCachedir(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "cache")
}

// docker-archive:///<provider_work_path>/<project_id>/images/<resource_id>.image.tar
// ex: docker-archive:///work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/images/2a7a8d75-a107-4a2d-9aff-f98678e143db.image.tar
func (n *Nextflow) formatContainerImagePath(projectID string, resourceID string) string {
	imageFileName := fmt.Sprintf("%s.image.tar", resourceID)

	return fmt.Sprintf("docker-archive://%s", filepath.Join(n.ProviderWorkPath, projectID, "images", imageFileName))
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/logs/<process_name>-<process_id>.out
// ex:  /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/efc2b423-39e8-11ef-8eb0-0800275aa132.job/logs/nf-splitLetters-618.out
func (n *Nextflow) formatNextFlowOutputPath(projectID string, jobID string) string {
	// for -o option
	jobFolderName := fmt.Sprintf("%s.job", jobID)
	outputOptions := fmt.Sprintf("-o %s", filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "logs", "%x-%j.out"))
	return outputOptions
}

// /<provider_work_path>/<project_id>/data/<resource_id>.data/
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/data/2a7a8d75-a107-4a2d-9aff-f98678e143db.data/
func (n *Nextflow) formatDatasetResourcePath(projectID string, resourceID string) string {
	datasetFolderPath := fmt.Sprintf("%s.data%c", resourceID, filepath.Separator)

	return filepath.Join(n.ProviderWorkPath, projectID, "data", datasetFolderPath)
}

func (n *Nextflow) formatRunOptions(projectID string, jobID string, taskResourceInfo []*pb.TaskResourceDetailInfo, outputPath []string) string {
	options := []string{}

	// for no bind home option
	options = append(options, "--no-home")

	// for no mount tmp option
	options = append(options, "--no-mount tmp")

	// for bind nextflow work folder
	options = append(options, fmt.Sprintf("--bind %s", n.formatWorkingDirectory(projectID, jobID)))

	// for bind dataset
	var datasetMountPaths []string
	for _, v := range taskResourceInfo {
		switch v.ResourceInfo.Type {
		case cnt.ResourceTypeDataset:
			datasetFolderPath := n.formatDatasetResourcePath(v.ResourceInfo.ProjectID, v.ResourceInfo.ID)
			// ex : /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/data/2a7a8d75-a107-4a2d-9aff-f98678e143db.data/:/mnt/data/
			if v.TaskResourceMountRelationInfo != nil {
				datasetMountPath := fmt.Sprintf("%s:%s", datasetFolderPath, *v.TaskResourceMountRelationInfo.MountPath)
				datasetMountPaths = append(datasetMountPaths, datasetMountPath)
			}
		}
	}
	if len(datasetMountPaths) > 0 {
		dataBindCmd := fmt.Sprintf("--bind %s", strings.Join(datasetMountPaths, ","))
		options = append(options, dataBindCmd)
	}

	// for bind output result
	var jobOutputMountPaths []string
	for _, v := range outputPath {
		// ex: work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/volumes/data
		localOutputPath := filepath.Join(n.formatJobOutputPath(projectID, jobID), v)
		// ex: work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/volumes/data:/data
		jobOutputMountPath := fmt.Sprintf("%s:%s", localOutputPath, v)
		jobOutputMountPaths = append(jobOutputMountPaths, jobOutputMountPath)
	}
	if len(jobOutputMountPaths) > 0 {
		outputBindCmd := fmt.Sprintf("--bind %s", strings.Join(jobOutputMountPaths, ","))
		options = append(options, outputBindCmd)
	}

	return strings.Join(options, " ")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/logs/pipeline_trace.txt
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/logs/pipeline_trace.txt
func (n *Nextflow) formatTracerFilePath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "logs", "pipeline_trace.txt")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/logs/debug.log
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/logs/debug.log
func (n *Nextflow) formatNextFlowLogFilePath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(n.ProviderWorkPath, projectID, "jobs", jobFolderName, "logs", "debug.log")
}

/*
extractJobParametersFromENV extracts job-related parameters from environment variables.

This function parses environment variables (envs) and extracts the following parameters:

- TASKS_PER_NODE: (int) The number of tasks per node.
- TIME_LIMIT: (string) The execution time limit for the job.
- TASKS: (int) The total number of tasks.

It returns a map[string]interface{} containing the extracted parameters.
If a parameter is not found in the environment variables, it will not be included in the returned map.
*/
func (n *Nextflow) extractJobParametersFromENVs(envs []string) ([]string, map[string]interface{}) {
	paramsMap := make(map[string]interface{})
	jobParams := map[string]bool{
		TasksPerNode: true,
		TimeLimit:    true,
		Tasks:        true,
	}
	newENVs := make([]string, 0, len(envs)) // 預先分配容量

	for _, env := range envs {
		paramKey := strings.SplitN(env, "=", 2) // 使用 SplitN 避免分割過多
		if len(paramKey) != 2 {
			newENVs = append(newENVs, env)
			continue
		}
		key := strings.ToUpper(paramKey[0])
		if _, ok := jobParams[key]; ok {
			paramsMap[key] = paramKey[1]
		} else {
			newENVs = append(newENVs, env)
		}
	}
	return newENVs, paramsMap
}
