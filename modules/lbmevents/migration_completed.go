package lbmevents

import "pegasus-cloud.com/aes/toolkits/littlebell"

type MigrationCompletedEvent struct{ littlebell.MessageStruct }

type MigrationCompleted struct {
	// @message resourceId
	// Resource ID
	ResourceID string `json:"resourceId"`
	// @message resourceName
	// Resource ID
	ResourceName string `json:"resourceName"`
	// @message source
	// 來源
	Source string `json:"source"`
	// @message type
	// 類型
	Type string `json:"type"`
	// @message updatedAt
	// 搬遷時間
	UpdatedAt string `json:"updatedAt"`
	// @message status
	// 狀態
	Status string `json:"status"`
	// @message creator
	// 創建者
	Creator string `json:"creator"`
	// @message expiredAt
	// 過期時間
	ExpiredAt string `json:"expiredAt"`
	// @message ad
	AvailabilityDistrict string `json:"ad"`
	_                    struct{}
}

func (e *MigrationCompletedEvent) Name() string {
	return "RDS_MIGRATION_COMPLETED"
}
