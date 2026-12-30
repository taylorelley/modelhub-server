package callback

import (
	"github.com/google/wire"
	mock_git "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/git/gitserver"
	mock_component "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/component"
	mock_callback "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/component/callback"
	"github.com/taylorelley/modelhub-server/builder/git/gitserver"
	"github.com/taylorelley/modelhub-server/builder/rpc"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/tests"
	"github.com/taylorelley/modelhub-server/component"
)

var MockedSyncVersionGeneratorSet = wire.NewSet(
	mock_callback.NewMockSyncVersionGenerator,
	wire.Bind(new(SyncVersionGenerator), new(*mock_callback.MockSyncVersionGenerator)),
)

type Mocks struct {
	stores               *tests.MockStores
	tagComponent         *mock_component.MockTagComponent
	spaceComponent       *mock_component.MockSpaceComponent
	syncVersionGenerator *mock_callback.MockSyncVersionGenerator
	gitServer            *mock_git.MockGitServer
	runtimeArchComponent *mock_component.MockRuntimeArchitectureComponent
}

var AllMockSet = wire.NewSet(
	wire.Struct(new(Mocks), "*"),
)

var MockCallbackSuperSet = wire.NewSet(
	component.MockedStoreSet, component.MockedComponentSet, MockedSyncVersionGeneratorSet, AllMockSet,
	component.ProvideTestConfig, component.MockedGitServerSet, component.MockedModerationSvcClientSet,
)

func NewTestSyncVersionGenerator(config *config.Config, stores *tests.MockStores) *syncVersionGeneratorImpl {
	return &syncVersionGeneratorImpl{
		multiSyncStore: stores.MultiSync,
	}
}

var SyncVersionGeneratorSet = wire.NewSet(NewTestSyncVersionGenerator)

func NewTestGitCallbackComponent(config *config.Config, stores *tests.MockStores, gitServer gitserver.GitServer, tagComponent component.TagComponent, modSvcClient rpc.ModerationSvcClient, syncVersionGenerator SyncVersionGenerator, runtimeArchComponent component.RuntimeArchitectureComponent, spaceComponent component.SpaceComponent) *gitCallbackComponentImpl {
	return &gitCallbackComponentImpl{
		config:                    config,
		gitServer:                 gitServer,
		tagComponent:              tagComponent,
		modSvcClient:              modSvcClient,
		modelStore:                stores.Model,
		datasetStore:              stores.Dataset,
		spaceComponent:            spaceComponent,
		spaceStore:                stores.Space,
		repoStore:                 stores.Repo,
		repoRelationStore:         stores.RepoRelation,
		mirrorStore:               stores.Mirror,
		syncVersionGenerator:      syncVersionGenerator,
		repoRuntimeFrameworkStore: stores.RepoRuntimeFramework,
		runtimeArchComponent:      runtimeArchComponent,
		runtimeArchStore:          stores.RuntimeArch,
		runtimeFrameworkStore:     stores.RuntimeFramework,
		tagStore:                  stores.Tag,
		tagRuleStore:              stores.TagRule,
		repositoryStatisticsStore: stores.RepositoryStatistics,
	}
}

var GitCallbackComponentSet = wire.NewSet(NewTestGitCallbackComponent)
