package cmd

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	temporal_worker "github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/temporal-worker"
	"github.com/taylorelley/modelhub-server/common/log"

	"github.com/spf13/cobra"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/accounting"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/aigateway"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/cron"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/dataviewer"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/deploy"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/errorx"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/git"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/logscan"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/migration"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/mirror"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/moderation"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/notification"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/repository"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/scaffold"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/start"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/sync"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/trigger"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/user"
	"github.com/taylorelley/modelhub-server/cmd/modelhub-server/cmd/version"
	"github.com/taylorelley/modelhub-server/common/config"
)

var (
	logLevel   string
	logFormat  string
	configFile string
)

var RootCmd = &cobra.Command{
	Use:          "modelhub-server",
	Short:        "Back-end API server for modelhub.",
	SilenceUsage: true,
	// Runs before the hooks of the subcommands, see cobra.EnableTraverseRunHooks.
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return checkServiceSecrets(strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name()+" "))
	},
}

// checkServiceSecrets stops a service from starting without the secrets it relies on.
func checkServiceSecrets(service string) error {
	if !config.RequiresSecrets(service) {
		return nil
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}
	return cfg.CheckServiceSecrets(service)
}

func init() {
	var err error
	defer func() {
		if err != nil {
			panic(err)
		}
	}()

	RootCmd.PersistentFlags().StringVarP(&logLevel, "log-level", "l", "info", "set log level to debug, info, warn, error or fatal (case-insensitive). default is INFO")
	RootCmd.PersistentFlags().StringVarP(&logFormat, "log-format", "f", "json", "set log format to json or text. default is json")
	RootCmd.PersistentFlags().StringVarP(&configFile, "config", "", "", "set config file path.")
	RootCmd.DisableAutoGenTag = true
	cobra.EnableTraverseRunHooks = true

	cobra.OnInitialize(func() {
		setupLog(logLevel, logFormat)
		config.SetConfigFile(configFile)
	})

	RootCmd.AddCommand(
		migration.Cmd,
		start.Cmd,
		logscan.Cmd,
		trigger.Cmd,
		deploy.Cmd,
		cron.Cmd,
		mirror.Cmd,
		accounting.Cmd,
		sync.Cmd,
		user.Cmd,
		git.Cmd,
		moderation.Cmd,
		dataviewer.Cmd,
		aigateway.Cmd,
		notification.Cmd,
		repository.Cmd,
		scaffold.Cmd,
		version.Cmd,
		errorx.Cmd,
		temporal_worker.Cmd,
	)

	addCommands()

}

func setupLog(lvl, format string) {
	logLevel := slog.LevelInfo.Level()
	var logger *slog.Logger
	if len(lvl) > 0 {
		err := logLevel.UnmarshalText([]byte(lvl))
		// logLevel not change if unmarshall failed
		if err != nil {
			fmt.Println("input invalid log level, use default log level INFO")
		}
	}
	// TODO:log source file position
	opt := &slog.HandlerOptions{AddSource: false, Level: logLevel}
	var handler slog.Handler
	switch format {
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, opt)
	default:
		handler = slog.NewTextHandler(os.Stdout, opt)
	}
	// Wrap the default handler with the TraceIDHandler
	h := &log.ContextHandler{Handler: log.NewRedactingHandler(handler)}

	fmt.Printf("init logger, level: %s, format: %s\n", logLevel.String(), format)
	logger = slog.New(h)
	slog.SetDefault(logger)
}
