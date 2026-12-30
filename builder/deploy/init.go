package deploy

import (
	"context"
	"fmt"

	"github.com/taylorelley/modelhub-server/common/types"
	"github.com/taylorelley/modelhub-server/component/reporter"
	"github.com/taylorelley/modelhub-server/component/reporter/sender"

	"github.com/taylorelley/modelhub-server/builder/deploy/common"
	"github.com/taylorelley/modelhub-server/builder/deploy/imagebuilder"
	"github.com/taylorelley/modelhub-server/builder/deploy/imagerunner"
	"github.com/taylorelley/modelhub-server/common/config"
)

var (
	defaultDeployer Deployer
)

func Init(c common.DeployConfig, config *config.Config, startJobs bool) error {
	// ib := imagebuilder.NewLocalBuilder()
	ib, err := imagebuilder.NewRemoteBuilder(c.ImageBuilderURL, c)
	if err != nil {
		panic(fmt.Errorf("failed to create image builder:%w", err))
	}
	ir, err := imagerunner.NewRemoteRunner(c.ImageRunnerURL, c)
	if err != nil {
		panic(fmt.Errorf("failed to create image runner:%w", err))
	}

	logReporter, err := reporter.NewAndStartLogCollector(context.TODO(), config, types.ClientTypeMODELHUB)
	if err != nil {
		return fmt.Errorf("failed to create log reporter:%w", err)
	}

	deployer, err := newDeployer(ib, ir, c, logReporter, config, startJobs)
	if err != nil {
		return fmt.Errorf("failed to create deployer:%w", err)
	}

	deployer.internalRootDomain = c.InternalRootDomain
	defaultDeployer = deployer
	return nil
}

func NewDeployer() Deployer {
	return defaultDeployer
}

// NewDeployerForReconcile creates a lightweight Deployer for reconcile cron jobs.
// It does NOT start accounting/runtime jobs, and does not require a logReporter or imageBuilder.
func NewDeployerForReconcile(cfg *config.Config, c common.DeployConfig) (Deployer, error) {
	ir, err := imagerunner.NewRemoteRunner(c.ImageRunnerURL, c)
	if err != nil {
		return nil, fmt.Errorf("failed to create image runner for reconcile deployer: %w", err)
	}
	return newDeployer(nil, ir, c, nil, cfg, false)
}

func safeGetSender(lr reporter.LogCollector) sender.LogSender {
	if lr == nil {
		return nil
	}
	return lr.GetSender()
}
