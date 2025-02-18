package tables

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type TaskResourceMountRelation struct {
	ID         string   `gorm:"not null;primary_key;type:varchar(36)"`
	ResourceID string   `gorm:"not null;type:varchar(36);uniqueIndex:TR"`
	TaskID     string   `gorm:"not null;type:varchar(36);uniqueIndex:TR"`
	MountPath  *string  `gorm:"type:varchar(256)"`
	Resource   Resource `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Task       Task     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

// BeforeCreate ...
func (t *TaskResourceMountRelation) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == "" {
		for {
			t.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&TaskResourceMountRelation{}).Where("id = ?", t.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
