package workflow

import (
	"log/slog"

	"github.com/taylorelley/modelhub-server/builder/temporal"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/notification/notifychannel/worker"

	// blank import to register workers via their init() function.
	_ "github.com/taylorelley/modelhub-server/notification/notifychannel/channel/email/workflow"
	_ "github.com/taylorelley/modelhub-server/notification/notifychannel/channel/internalmsg/workflow"
)

func createWorker(cfg *config.Config, workflowClient temporal.Client) {
	for name, creator := range worker.GetWorkerCreators() {
		slog.Info("Starting worker for notification channel", "channel", name)
		creator(cfg, workflowClient)
	}
	extendWorker(cfg, workflowClient)
}
