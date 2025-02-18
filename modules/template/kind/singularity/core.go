package singularity

import (
	"fmt"
	"path/filepath"
	"strings"
)

const (
	templateName = "singularity"

	// template job's Data Key
	JobID                   = "JOB_ID"
	TresPerNode             = "TRES_PER_NODE"
	CurrentWorkingDirectory = "CURRENT_WORKING_DIRECTORY"
	AgentUserGroup          = "AGENT_USER_GROUP"
	StandardOutput          = "STANDARD_OUTPUT"
	Environment             = "ENVIRONMENT"
	InputMountPaths         = "INPUT_MOUNT_PATHS"
	OutputMountPaths        = "OUTPUT_MOUNT_PATHS"
	SifFile                 = "SIF_FILE"
	Command                 = "COMMAND"
	SlurmOutputFolder       = "SLURM_OUTPUT_FOLDER"
	PreScript               = "PRE_SCRIPT"
	TasksPerNode            = "TASKS_PER_NODE"
	TimeLimit               = "TIME_LIMIT"
	Tasks                   = "TASKS"
)

type Singularity struct {
	JobID            string
	TaskID           string
	Partitions       []string
	ProviderWorkPath string
	AgentUserGroup   string
	AgentUsername    string
	PreScript        string
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/logs/<slurm_job_id>.out
// ex:  /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/efc2b423-39e8-11ef-8eb0-0800275aa132.job/logs/401.out
func (s *Singularity) formatStandardOutputPath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(s.ProviderWorkPath, projectID, "jobs", jobFolderName, "logs", "%j.out")
}

// docker-archive:///<provider_work_path>/<project_id>/images/<resource_id>.image.tar
// ex: docker-archive:///work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/images/2a7a8d75-a107-4a2d-9aff-f98678e143db.image.tar
func (s *Singularity) formatImageResourcePath(projectID string, resourceID string) string {
	imageFileName := fmt.Sprintf("%s.image.tar", resourceID)

	return fmt.Sprintf("docker-archive://%s", filepath.Join(s.ProviderWorkPath, projectID, "images", imageFileName))
}

// /<provider_work_path>/<project_id>/data/<resource_id>.data/
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/data/2a7a8d75-a107-4a2d-9aff-f98678e143db.data/
func (s *Singularity) formatDatasetResourcePath(projectID string, resourceID string) string {
	datasetFolderPath := fmt.Sprintf("%s.data%c", resourceID, filepath.Separator)

	return filepath.Join(s.ProviderWorkPath, projectID, "data", datasetFolderPath)
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job/volumes
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job/volumes
func (s *Singularity) formatJobOutputPath(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(s.ProviderWorkPath, projectID, "jobs", jobFolderName, "volumes")
}

// /<provider_work_path>/<project_id>/jobs/<job_id>.job
// ex: /work/pegasus/rds/14735dfa-5553-46cc-b4bd-405e711b223f/jobs/f07e5531-39ea-11ef-8eb0-0800275aa132.job
func (s *Singularity) formatCurrentWorkingDirectory(projectID string, jobID string) string {
	jobFolderName := fmt.Sprintf("%s.job", jobID)

	return filepath.Join(s.ProviderWorkPath, projectID, "jobs", jobFolderName)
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
func (s *Singularity) extractJobParametersFromENVs(envs []string) ([]string, map[string]interface{}) {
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

	// 設定預設值為 nil
	for param := range jobParams {
		if _, ok := paramsMap[param]; !ok {
			paramsMap[param] = nil
		}
	}

	return newENVs, paramsMap
}
