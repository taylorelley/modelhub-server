package accounting

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/taylorelley/modelhub-server/builder/instrumentation"

	"github.com/spf13/cobra"
	"github.com/taylorelley/modelhub-server/accounting/consumer"
	"github.com/taylorelley/modelhub-server/accounting/router"
	"github.com/taylorelley/modelhub-server/api/httpbase"
	bldmq "github.com/taylorelley/modelhub-server/builder/mq"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/i18n"
)

var launchCmd = &cobra.Command{
	Use:     "launch",
	Short:   "Launch accounting server",
	Example: serverExample(),
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		cfg, err := config.LoadConfig()
		if err != nil {
			return err
		}
		slog.Debug("config", slog.Any("data", cfg))
		// Check APIToken length
		if len(cfg.APIToken) < 128 {
			return fmt.Errorf("API token length is less than 128, please check")
		}
		dbConfig := database.DBConfig{
			Dialect: database.DatabaseDialect(cfg.Database.Driver),
			DSN:     cfg.Database.DSN,
		}
		if err := database.InitDB(dbConfig); err != nil {
			slog.Error("failed to initialize database", slog.Any("error", err))
			return fmt.Errorf("database initialization failed: %w", err)
		}

		mqFactory, err := bldmq.GetOrInitMessageQueueFactory(cfg)
		if err != nil {
			return fmt.Errorf("failed to creating message queue factory: %w", err)
		}

		// Do metering
		metering, err := consumer.NewMetering(cfg, mqFactory)
		if err != nil {
			return fmt.Errorf("failed to create metering: %w", err)
		}
		metering.Run()

		err = createAdvancedConsumer(cfg, mqFactory)
		if err != nil {
			return fmt.Errorf("failed to create advanced consumer: %w", err)
		}

		i18n.InitLocalizersFromEmbedFile()

		stopOtel, err := instrumentation.SetupOTelSDK(context.Background(), cfg, instrumentation.Account)
		if err != nil {
			panic(err)
		}

		r, err := router.NewAccountRouter(cfg, mqFactory)
		if err != nil {
			return fmt.Errorf("failed to init router: %w", err)
		}
		slog.Info("http server is running", slog.Any("port", cfg.Accounting.Port))
		server := httpbase.NewGracefulServer(
			httpbase.GraceServerOpt{
				Port: cfg.Accounting.Port,
			},
			r,
		)
		server.Run()
		_ = stopOtel(context.Background())
		return nil
	},
}

func serverExample() string {
	return `
# for development
modelhub-server accounting launch
`
}
