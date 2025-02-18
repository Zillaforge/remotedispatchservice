package migrator

import (
	gArgs "RemoteDispatchService/cmd/args"
	gComm "RemoteDispatchService/cmd/common"
	"RemoteDispatchService/configs"
	cnt "RemoteDispatchService/constants"
	"RemoteDispatchService/server"
	"fmt"

	"github.com/spf13/cobra"
)

func StartCmd() (cmd *cobra.Command) {
	description := "Start %s Migrator Service"
	cmd = &cobra.Command{
		Use:   "start",
		Short: fmt.Sprintf(description, cnt.UpperAbbrName),
		Long:  fmt.Sprintf(description, cnt.PascalCaseName),
		Run: func(cmd *cobra.Command, args []string) {
			server.RunMigrator()
		},
		PreRun: func(cmd *cobra.Command, args []string) {
			configs.InitMigrator()
			gComm.MergeConfig(gArgs.CfgFileMigrator)
		},
	}
	return
}
