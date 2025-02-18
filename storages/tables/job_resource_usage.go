package tables

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type JobResourceUsage struct {
	ID         string   `gorm:"not null;primary_key;type:varchar(36)"`
	JobID      string   `gorm:"not null;type:varchar(36);uniqueIndex:JR"`
	ResourceID string   `gorm:"not null;type:varchar(36);uniqueIndex:JR"`
	Job        Job      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Resource   Resource `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

// BeforeCreate ...
func (j *JobResourceUsage) BeforeCreate(tx *gorm.DB) (err error) {
	if j.ID == "" {
		for {
			j.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&JobResourceUsage{}).Where("id = ?", j.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
