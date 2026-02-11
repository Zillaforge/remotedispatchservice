package logger

import "github.com/Zillaforge/remotedispatchserviceclient/pb"

type (
	JobCreationFormatterParams struct {
		CloudInfraLogType string         `json:"cloudinfra_log_type"`
		Task              TaskInfo       `json:"task"`
		Job               JobInfo        `json:"job"`
		Resources         []ResourceInfo `json:"resources"`
		Action            struct {
			// Time is operation time. This is auto generation. DO NOT MODIFY
			Time string `json:"time"`
		} `json:"action"`
	}

	JobInfo struct {
		ID        string `json:"id"`
		OutputURI string `json:"output_uri"`
		RefTarget string `json:"ref_target"`
		Status    string `json:"status"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	TaskInfo struct {
		ID               string   `json:"id"`
		Command          string   `json:"command"`
		Environments     []string `json:"environments"`
		FlavorID         string   `json:"flavor_id"`
		Namespace        string   `json:"namespace"`
		OutputMountPaths []string `json:"output_mount_paths"`
		Provider         string   `json:"provider"`
		ProjectID        string   `json:"project_id"`
		SkeletonID       string   `json:"skeleton_id"`
		UserID           string   `json:"user_id"`
		CreatedAt        string   `json:"created_at"`
		UpdatedAt        string   `json:"updated_at"`
	}

	ResourceInfo struct {
		ID        string `json:"id"`
		MountPath string `json:"mount_path"`
	}
)

func (j *JobCreationFormatterParams) Writer() {
	j.writer()
}

func (j *JobCreationFormatterParams) SetTaskResourcesLogInfo(task *pb.TaskDetailInfo) *JobCreationFormatterParams {
	if task == nil {
		return j
	}
	// set TaskInfo
	j.Task.ID = task.TaskInfo.ID
	j.Task.Command = task.TaskInfo.Command
	j.Task.Environments = task.TaskInfo.Environments
	j.Task.FlavorID = task.TaskInfo.FlavorID
	j.Task.Namespace = task.TaskInfo.Namespace
	j.Task.OutputMountPaths = task.TaskInfo.OutputMountPaths
	j.Task.Provider = task.TaskInfo.Provider
	j.Task.ProjectID = task.TaskInfo.ProjectID
	j.Task.SkeletonID = task.TaskInfo.SkeletonID
	j.Task.UserID = task.TaskInfo.UserID
	j.Task.CreatedAt = task.TaskInfo.CreatedAt
	j.Task.UpdatedAt = task.TaskInfo.UpdatedAt

	// set TaskResourcesMountRelationInfo
	for _, data := range task.TaskResourceDetailInfos {
		resource := ResourceInfo{
			ID: data.TaskResourceMountRelationInfo.ID,
		}
		if data.TaskResourceMountRelationInfo.MountPath != nil {
			resource.MountPath = *data.TaskResourceMountRelationInfo.MountPath
		}
		j.Resources = append(j.Resources, resource)
	}
	return j
}

func (j *JobCreationFormatterParams) SetJobLogInfo(job *pb.JobInfo) *JobCreationFormatterParams {
	if job == nil {
		return j
	}
	// set JobInfo
	j.Job.ID = job.ID
	if job.OutputURI != nil {
		j.Job.OutputURI = *job.OutputURI
	}
	if job.RefTarget != nil {
		j.Job.RefTarget = *job.RefTarget
	}
	j.Job.Status = job.Status
	j.Job.CreatedAt = job.CreatedAt
	j.Job.UpdatedAt = job.UpdatedAt
	return j
}
