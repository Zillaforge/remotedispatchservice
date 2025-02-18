package tables

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type Task struct {
	ID                         string         `gorm:"not null;primary_key;type:varchar(36)"`
	Name                       string         `gorm:"not null;type:varchar(64)"`
	Command                    string         `gorm:"not null;type:text"`
	Description                string         `gorm:"not null;type:text"`
	Environments               datatypes.JSON `gorm:"check:json_valid(environments);default:'[]'"`
	FlavorID                   string         `gorm:"not null;type:varchar(36)"`
	Namespace                  string         `gorm:"not null;type:varchar(32);check:Namespace IN ('public','private','none')"`
	OutputMountPaths           datatypes.JSON `gorm:"check:json_valid(output_mount_paths);default:'[]'"`
	Provider                   string         `gorm:"not null;type:varchar(36)"`
	ProjectID                  string         `gorm:"not null;type:varchar(36)"`
	SkeletonID                 string         `gorm:"not null;type:varchar(36)"`
	UserID                     string         `gorm:"not null;type:varchar(36)"`
	Webhook                    string         `gorm:"not null;type:varchar(512)"`
	IsDeleted                  bool           `gorm:"not null;type:TINYINT(1);default:0"`
	CreatedAt                  time.Time
	UpdatedAt                  time.Time
	Flavor                     Flavor                      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	Skeleton                   Skeleton                    `gorm:"constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
	TaskResourceMountRelations []TaskResourceMountRelation `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

// BeforeCreate ...
func (t *Task) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == "" {
		for {
			t.ID = uuid.Must(uuid.NewRandom()).String()
			var count int64
			if err = tx.Model(&Task{}).Where("id = ?", t.ID).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				break
			}
		}
	}
	return nil
}
