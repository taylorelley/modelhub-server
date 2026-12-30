package sync

import (
	"github.com/spf13/cobra"
)

func init() {
	// add subcommands here
	Cmd.AddCommand(InitCmd)
	Cmd.AddCommand(syncServerCmd)
	Cmd.AddCommand(cmdClearSyncVersion)
}

var Cmd = &cobra.Command{
	Use:   "sync",
	Short: "entry point for mirror jobs",
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}
