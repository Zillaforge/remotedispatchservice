package versions

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

type id_0_1_1_JobMigration struct {
	IsCalculated bool `gorm:"not null;type:TINYINT(1);default:0"`
	IsDeleted    bool `gorm:"not null;type:TINYINT(1);default:0"`
}

func getID_0_1_1_Migrate() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "0.1.1",
		Migrate: func(tx *gorm.DB) error {
			// 新增 is_calculated 與 is_deleted 欄位
			for _, name := range []string{"IsCalculated", "IsDeleted"} {
				if err := tx.Table("job").Migrator().AddColumn(&id_0_1_1_JobMigration{}, name); err != nil {
					return err
				}
			}
			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			// 移除 is_calculated 與 is_deleted 欄位
			for _, name := range []string{"IsCalculated", "IsDeleted"} {
				if err := tx.Table("job").Migrator().DropColumn(&id_0_1_1_JobMigration{}, name); err != nil {
					return err
				}
			}
			return nil
		},
	}
}
