package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type JobResource struct {
	ID        string         `gorm:"not null;primary_key;type:varchar(36)"`
	Extra     datatypes.JSON `gorm:"check:json_valid(extra);default:'{}'"`
	JobID     string         `gorm:"not null;type:varchar(36);uniqueIndex:JT"`
	Provider  string         `gorm:"not null;type:varchar(36)"`
	Status    string         `gorm:"not null;type:varchar(32)"`
	Type      string         `gorm:"not null;type:varchar(16);uniqueIndex:JT"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Job       Job `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

// BeforeCreate ...
func (j *JobResource) BeforeCreate(tx *gorm.DB) (err error) {
	if j.ID == "" {
		for {
			j.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&JobResource{}).Where("id = ?", j.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
