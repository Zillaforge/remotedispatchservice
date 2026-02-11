package lbmevents

import "github.com/Zillaforge/toolkits/littlebell"

type JobCompletedEvent struct{ littlebell.MessageStruct }

type JobCompleted struct {
	// @message taskId
	// Task ID
	TaskID string `json:"taskId"`
	// @message taskName
	// Task 名稱
	TaskName string `json:"taskName"`
	// @message jobId
	// Job ID
	JobID string `json:"jobId"`
	// @message startedAt
	// 運行開始時間
	StartedAt string `json:"startedAt"`
	// @message endedAt
	// 運行結束時間
	EndedAt string `json:"endedAt"`
	// @message updatedAt
	// Job 更新時間
	UpdatedAt string `json:"updatedAt"`
	// @message status
	// 運行結果
	Status string `json:"status"`
	// @message ad
	AvailabilityDistrict string `json:"ad"`
	_                    struct{}
}

func (e *JobCompletedEvent) Name() string {
	return "RDS_JOB_COMPLETED"
}
