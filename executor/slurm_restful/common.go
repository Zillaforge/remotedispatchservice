package slurm_restful

import (
	"RemoteDispatchService/executor/common"
)

type (
	Handler struct {
		ProviderName     string
		Host             string
		UserGroup        string
		Username         string
		Timeout          int
		Version          string
		TokenTTL         int
		PreScript        string
		SSHInfo          SSHInfo
		ProviderWorkPath string
		Partitions       []string
		ResourceMap      map[string]common.ResourceInfo
		_                struct{}
	}

	SSHInfo struct {
		Host            string
		Username        string
		Password        string
		CertificatePath string
		SudoMode        bool
		_               struct{}
	}

	getSlurmTokenInput struct {
	}

	getSlurmTokenOutput struct {
		Token string
	}

	getJobTemplateInput struct {
		JobID      string
		SkeletonID string
		TaskID     string
	}

	getJobTemplateOutput struct {
		Body []byte
		Type string
	}

	CreateJobBody struct {
		Job    map[string]interface{} `json:"job"`
		Script string                 `json:"script"`
	}

	CreateJobOutput struct {
		Result JobResult                `json:"result"`
		Errors []map[string]interface{} `json:"errors"`
	}
	DeleteJobOutput struct {
		Result JobResult                `json:"result"`
		Errors []map[string]interface{} `json:"errors"`
	}
	JobResult struct {
		JobID            int      `json:"job_id"`
		StepID           string   `json:"step_id"`
		JobState         []string `json:"job_state"`
		ErrorCode        int      `json:"error_code"`
		Error            string   `json:"error"`
		JobSubmitUserMsg string   `json:"job_submit_user_msg"`
		StartTime        NoValue  `json:"start_time"`
		EndTime          NoValue  `json:"end_time"`
	}
	NoValue struct {
		Number int64 `json:"number"`
		Set    bool  `json:"set"`
	}
	GetJobOutput struct {
		Jobs   []JobInfo                `json:"jobs"`
		Errors []map[string]interface{} `json:"errors"`
	}
	JobInfo struct {
		JobID    int      `json:"job_id"`
		JobName  string   `json:"name"`
		JobState JobState `json:"state"`
		JobTime  JobTime  `json:"time"`
	}
	JobState struct {
		Current []string `json:"current"`
	}

	JobTime struct {
		Start int64 `json:"start"`
		End   int64 `json:"end"`
	}

	createRemoteFilePathInput struct {
		RemotePath string
	}

	scpNFScriptsToRemote struct {
		NFScriptsFileURI string
		RemotePath       string
		CustomConfig     []byte
	}

	skeletonSource struct {
		RestfulTemplate restfulTemplateInfo `json:"restfulTemplate"`
		CustomConfig    string              `json:"customConfig"`
	}

	restfulTemplateInfo struct {
		Job    map[string]interface{} `json:"job"`
		Script string                 `json:"script"`
	}
)
