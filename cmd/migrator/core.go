package migrator

import (
	"RemoteDispatchService/cmd/args"
	cnt "RemoteDispatchService/constants"
	"path"

	"github.com/spf13/cobra"
)

var _migratorConfig string = path.Join(cnt.GlobalConfigPath, "rds-migrator.yaml")

// NewMigratorCmd ...
func NewMigratorCmd() (cmd *cobra.Command) {
	cmd = &cobra.Command{
		Use: "migrator",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}
	cmd.AddCommand(StartCmd())
	cmd.PersistentFlags().StringVarP(&args.CfgFileMigrator, "migrator-config", "m", _migratorConfig, "migrator config file")
	return
}
