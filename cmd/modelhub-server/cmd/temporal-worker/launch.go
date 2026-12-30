package temporal_worker

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/taylorelley/modelhub-server/aigateway/httparchive"
	"github.com/taylorelley/modelhub-server/moderation/checker"

	"github.com/taylorelley/modelhub-server/builder/deploy"
	"github.com/taylorelley/modelhub-server/builder/deploy/common"
	"github.com/taylorelley/modelhub-server/builder/deploy/imagebuilder"
	"github.com/taylorelley/modelhub-server/builder/deploy/imagerunner"
	"github.com/taylorelley/modelhub-server/builder/event"
	"github.com/taylorelley/modelhub-server/builder/git"
	"github.com/taylorelley/modelhub-server/builder/instrumentation"
	"github.com/taylorelley/modelhub-server/component/reporter"

	"github.com/spf13/cobra"
	serverworkflow "github.com/taylorelley/modelhub-server/api/workflow"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/builder/temporal"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	moderationworkflow "github.com/taylorelley/modelhub-server/moderation/workflow"
	notificationworkflow "github.com/taylorelley/modelhub-server/notification/workflow"
	userworkflow "github.com/taylorelley/modelhub-server/user/workflow"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/log"
)

var initVersionWorker = func(cfg *config.Config, temporalClient temporal.Client) error {
	return nil
}

var registerEditionModerationWorker = func(*config.Config, temporal.Client) {}

var cmdLaunch = &cobra.Command{
	Use:     "launch",
	Short:   "Launch temporal worker server",
	Example: serverExample(),
	RunE: func(cmd *cobra.Command, args []string) (err error) {
		cfg, err := config.LoadConfig()
		if err != nil {
			return fmt.Errorf("failed to load config, error: %w", err)
		}
		stopOtel, err := instrumentation.SetupOTelSDK(context.Background(), cfg, instrumentation.TemporalWorker)
		if err != nil {
			panic(err)
		}

		dbConfig := database.DBConfig{
			Dialect: database.DatabaseDialect(cfg.Database.Driver),
			DSN:     cfg.Database.DSN,
		}
		if err := database.InitDB(dbConfig); err != nil {
			return fmt.Errorf("failed to init database, error: %w", err)
		}

		policyCtx, stopPolicy := context.WithCancel(cmd.Context())
		defer stopPolicy()
		if err := checker.StartPolicy(policyCtx, cfg); err != nil {
			return fmt.Errorf("initialize moderation policy: %w", err)
		}

		slog.Info("init event publisher")
		err = event.InitEventPublisher(cfg)
		if err != nil {
			return fmt.Errorf("fail to initialize message queue, %w", err)
		}

		// Video status polling runs in this process, not in the Gateway HTTP server.
		archiveConfig := *cfg
		if archiveConfig.HTTPArchive.Directory != "" {
			archiveConfig.HTTPArchive.Directory = filepath.Join(cfg.HTTPArchive.Directory, "temporal-worker")
		}
		archiveCleanup, err := httparchive.Init(&archiveConfig)
		if err != nil {
			slog.Error("HTTP archive unavailable; worker continues without capture until restart", "error", err)
			archiveCleanup = func() {}
		}
		defer archiveCleanup()

		deploy.DeployWorkflow = func(buildTask, runTask *database.DeployTask) {
			if err := serverworkflow.StartNewDeployTaskWithCancelOld(buildTask, runTask); err != nil {
				slog.Error("start new build and deploy task failed", slog.Any("error", err))
			}
		}
		slog.Info("init model inference deployer")
		err = deploy.Init(common.BuildDeployConfig(cfg), cfg, false)
		if err != nil {
			return fmt.Errorf("failed to init deploy: %w", err)
		}

		slog.Info("start server temporal workflow")
		err = serverworkflow.StartWorkflow(cfg, true)
		if err != nil {
			return fmt.Errorf("failed to start server workflow, error: %w", err)
		}

		slog.Info("starting shared temporal client")
		temporalClient, err := temporal.NewClient(client.Options{
			HostPort: cfg.WorkFLow.Endpoint,
			Logger:   log.NewStructuredLogger(slog.Default()),
			ConnectionOptions: client.ConnectionOptions{
				GetSystemInfoTimeout: time.Duration(cfg.Temporal.GetSystemInfoTimeout) * time.Second,
			},
		}, instrumentation.TemporalWorker)
		if err != nil {
			return fmt.Errorf("unable to create temporal client, error: %w", err)
		}

		if cfg.SensitiveCheck.Enable || checker.SupportsLivePolicy {
			slog.Info("register moderation temporal workflow")
			moderationworkflow.RegisterWorker(cfg, temporalClient)
		}
		registerEditionModerationWorker(cfg, temporalClient)

		slog.Info("register notification temporal workflow")
		notificationworkflow.RegisterWorker(cfg, temporalClient)

		slog.Info("register user temporal workflow")
		userworkflow.RegisterWorker(cfg, temporalClient)

		slog.Info("start deploy temporal workflow")
		deployCfg := common.BuildDeployConfig(cfg)

		gitserver, err := git.NewGitServer(cfg)
		if err != nil {
			return err
		}
		lr, err := reporter.NewAndStartLogCollector(context.TODO(), cfg, types.ClientTypeMODELHUB)
		if err != nil {
			return fmt.Errorf("failed to create log reporter:%w", err)
		}
		ib, err := imagebuilder.NewRemoteBuilder(cfg.Space.BuilderEndpoint, deployCfg)
		if err != nil {
			panic(fmt.Errorf("failed to create image builder:%w", err))
		}
		ir, err := imagerunner.NewRemoteRunner(cfg.Space.RunnerEndpoint, deployCfg)
		if err != nil {
			panic(fmt.Errorf("failed to create image runner:%w", err))
		}
		ds := database.NewDeployTaskStore()
		ts := database.NewAccessTokenStore()
		ss := database.NewSpaceStore()
		ms := database.NewModelStore()
		rfs := database.NewRuntimeFrameworksStore()
		urs := database.NewUserResourcesStore()
		mds := database.NewMetadataStore()
		cls := database.NewClusterInfoStore()
		err = serverworkflow.StartDeployWorker(cmd.Context(), cfg, temporalClient, lr, ib, ir, gitserver, ds, ts, ss, ms, rfs, urs, mds, cls)
		if err != nil {
			return fmt.Errorf("failed to start deploy worker, error: %w", err)
		}

		if err := initVersionWorker(cfg, temporalClient); err != nil {
			return fmt.Errorf("failed to start user worker, error: %w", err)
		}

		err = temporalClient.Start()
		if err != nil {
			return fmt.Errorf("failed to start worker, error: %w", err)
		}

		slog.Info("all workers started")

		<-cmd.Context().Done()

		slog.Info("worker shutting down")
		_ = stopOtel(context.Background())
		temporalClient.Stop()
		return nil
	},
}

func serverExample() string {
	return `modelhub-server temporal-worker --config=config/config.yaml`
}
