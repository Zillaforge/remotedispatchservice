package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Job struct {
	ID           string         `gorm:"not null;primary_key;type:varchar(36)"`
	Extra        datatypes.JSON `gorm:"check:json_valid(extra);default:'{}'"`
	OutputURI    *string        `gorm:"type:varchar(512)"`
	Provider     string         `gorm:"not null;type:varchar(36)"`
	RefTarget    *string        `gorm:"type:varchar(36)"`
	Status       string         `gorm:"not null;type:varchar(32)"`
	TaskID       string         `gorm:"not null;type:varchar(36)"`
	IsCalculated bool           `gorm:"not null;type:TINYINT(1);default:0"`
	IsDeleted    bool           `gorm:"not null;type:TINYINT(1);default:0"`
	IsTerminated bool           `gorm:"not null;type:TINYINT(1);default:0"`
	StartedAt    *time.Time
	EndedAt      *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Task         Task `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

// BeforeCreate ...
func (j *Job) BeforeCreate(tx *gorm.DB) (err error) {
	if j.ID == "" {
		for {
			j.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&Job{}).Where("id = ?", j.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
