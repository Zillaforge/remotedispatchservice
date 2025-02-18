package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Resource struct {
	ID          string         `gorm:"not null;primary_key;type:varchar(36)"`
	Name        string         `gorm:"not null;type:varchar(64)"`
	Description string         `gorm:"not null;type:text"`
	Extra       datatypes.JSON `gorm:"check:json_valid(extra);default:'{}'"`
	Namespace   string         `gorm:"not null;type:varchar(32)"`
	ProjectID   string         `gorm:"not null;type:varchar(36)"`
	Provider    string         `gorm:"not null;type:varchar(36)"`
	Status      string         `gorm:"not null;type:varchar(32);default:'pending'"`
	Type        string         `gorm:"not null;type:varchar(16);"`
	URI         string         `gorm:"not null;type:varchar(512)"`
	UserID      string         `gorm:"not null;type:varchar(36)"`
	ExpiredAt   *time.Time
	LastSyncAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	_           struct{}
}

// BeforeCreate ...
func (r *Resource) BeforeCreate(tx *gorm.DB) (err error) {
	if r.ID == "" {
		for {
			r.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&Resource{}).Where("id = ?", r.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
