package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Skeleton struct {
	ID          string `gorm:"not null;primary_key;type:varchar(36)"`
	Name        string `gorm:"not null;type:varchar(64)"`
	Description string `gorm:"not null;type:text"`
	Enable      bool   `gorm:"default:true"`
	Source      string `gorm:"not null;type:text"`
	Type        string `gorm:"not null;type:varchar(16)"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// BeforeCreate ...
func (s *Skeleton) BeforeCreate(tx *gorm.DB) (err error) {
	if s.ID == "" {
		for {
			s.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&Skeleton{}).Where("id = ?", s.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
