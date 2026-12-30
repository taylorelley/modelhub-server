//go:build !ee && !saas

package activity

import (
	"log/slog"

	aigatewaytask "github.com/taylorelley/modelhub-server/aigateway/task"
	"github.com/taylorelley/modelhub-server/builder/deploy"
	"github.com/taylorelley/modelhub-server/builder/deploy/common"
	"github.com/taylorelley/modelhub-server/builder/git/gitserver"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/component"
	"github.com/taylorelley/modelhub-server/component/callback"
)

type stores struct {
	deployTask   database.DeployTaskStore
	argoWorkFlow database.ArgoWorkFlowStore
}

type Activities struct {
	config                 *config.Config
	callback               callback.GitCallbackComponent
	recom                  component.RecomComponent
	gitServer              gitserver.GitServer
	rftScanner             component.RuntimeArchitectureComponent
	repoComponent          component.RepoComponent
	industryTag            component.IndustryTagComponent
	asyncGenerationService aigatewaytask.AsyncGenerationService
	stores                 stores

	// Deploy reconcile
	deployer     deploy.Deployer
	deployConfig common.DeployConfig
}

func NewActivities(
	cfg *config.Config,
	callback callback.GitCallbackComponent,
	recom component.RecomComponent,
	gitServer gitserver.GitServer,
	rftScanner component.RuntimeArchitectureComponent,
	repoComponent component.RepoComponent,
	industryTag component.IndustryTagComponent,
	asyncGenerationService aigatewaytask.AsyncGenerationService,
) *Activities {
	stores := stores{
		deployTask:   database.NewDeployTaskStore(),
		argoWorkFlow: database.NewArgoWorkFlowStore(),
	}

	return &Activities{
		config:                 cfg,
		callback:               callback,
		recom:                  recom,
		gitServer:              gitServer,
		stores:                 stores,
		rftScanner:             rftScanner,
		repoComponent:          repoComponent,
		industryTag:            industryTag,
		asyncGenerationService: asyncGenerationService,
		deployer:               newDeployerForReconcile(cfg),
		deployConfig:           common.BuildDeployConfig(cfg),
	}
}

func newDeployerForReconcile(cfg *config.Config) deploy.Deployer {
	dc := common.BuildDeployConfig(cfg)
	d, err := deploy.NewDeployerForReconcile(cfg, dc)
	if err != nil {
		slog.Error("failed to create deployer for reconcile", "error", err)
		return nil
	}
	return d
}
