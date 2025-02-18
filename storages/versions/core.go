package versions

import "github.com/go-gormigrate/gormigrate/v2"

// Get the all migration list
func Get() (versions []*gormigrate.Migration) {
	return []*gormigrate.Migration{
		getID_0_1_0_Migrate(),
		getID_0_1_1_Migrate(),
		getID_0_1_2_Migrate(),
		getID_0_1_3_Migrate(),
	}
}
