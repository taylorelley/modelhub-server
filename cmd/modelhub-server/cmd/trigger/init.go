package trigger

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"
	"github.com/taylorelley/modelhub-server/builder/git"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/config"
)

func init() {
	Cmd.AddCommand(
		gitCallbackCmd,
		fixOrgCasdoorUserCmd,
		fixCasdoorUsernameCmd,
		updateRepoCmd,
		fixRepoSourceCmd,
		migrateRepoPathCmd,
		calculateRepoSizeCmd,
		cleanStagingBranchesCmd,
	)
	addCommands()
}

var Cmd = &cobra.Command{
	Use:   "trigger",
	Short: "trigger a specific command",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) (err error) {
		config, err := config.LoadConfig()
		if err != nil {
			return
		}

		dbConfig := database.DBConfig{
			Dialect: database.DatabaseDialect(config.Database.Driver),
			DSN:     config.Database.DSN,
		}

		if err := database.InitDB(dbConfig); err != nil {
			slog.Error("failed to initialize database", slog.Any("error", err))
			return fmt.Errorf("database initialization failed: %w", err)
		}
		rs = database.NewRepoStore()
		gs, err = git.NewGitServer(config)
		if err != nil {
			return
		}

		return
	},
	Run: func(cmd *cobra.Command, args []string) {
		_ = cmd.Help()
	},
}
