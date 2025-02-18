package versions

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type id_0_1_0_FlavorMigration struct {
	Provider string `gorm:"not null;type:varchar(36)"`
}

func getID_0_1_0_Migrate() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "0.1.0",
		Migrate: func(tx *gorm.DB) error {
			// add column provider
			if err := tx.Table("flavor").Migrator().AddColumn(&id_0_1_0_FlavorMigration{}, "Provider"); err != nil {
				return err
			}
			// update the already exist flavor with provider value
			if err := tx.Table("flavor").Where("provider = ?", "").Update("provider", "slurm").Error; err != nil {
				return err
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// drop column provider
			if err := tx.Table("flavor").Migrator().DropColumn(&id_0_1_0_FlavorMigration{}, "Provider"); err != nil {
				return err
			}
			return nil
		},
	}
}
