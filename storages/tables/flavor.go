package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Flavor struct {
	ID        string         `gorm:"not null;primary_key;type:varchar(36)"`
	Name      string         `gorm:"not null;type:varchar(64)"`
	MetaData  datatypes.JSON `gorm:"check:json_valid(meta_data);default:'{}'"`
	Provider  string         `gorm:"not null;type:varchar(36)"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// BeforeCreate ...
func (f *Flavor) BeforeCreate(tx *gorm.DB) (err error) {
	if f.ID == "" {
		for {
			f.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&Flavor{}).Where("id = ?", f.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
