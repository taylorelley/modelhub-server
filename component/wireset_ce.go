//go:build !saas && !ee

package component

import (
	"github.com/google/wire"
	mock_accounting "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/accounting"
	mock_dataviewer_client "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/dataviewer"
	mock_deploy "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/deploy"
	mock_git "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/git/gitserver"
	mock_importer "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/importer"
	mock_multisync "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/multisync"
	mock_preader "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/parquet"
	mock_rebac "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/rebac"
	mock_rpc "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/rpc"
	mock_rsa "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/rsa"
	mock_s3 "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/builder/store/s3"
	mock_checker "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/component/checker"
	mock_cache "github.com/taylorelley/modelhub-server/_mocks/github.com/taylorelley/modelhub-server/mirror/cache"
	"github.com/taylorelley/modelhub-server/builder/deploy"
	"github.com/taylorelley/modelhub-server/builder/git/gitserver"
	"github.com/taylorelley/modelhub-server/builder/rebac"
	"github.com/taylorelley/modelhub-server/builder/rpc"
	"github.com/taylorelley/modelhub-server/builder/store/s3"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/tests"
	"github.com/taylorelley/modelhub-server/mirror/cache"
)

type Mocks struct {
	stores           *tests.MockStores
	components       *mockedComponents
	gitServer        *mock_git.MockGitServer
	userSvcClient    *mock_rpc.MockUserSvcClient
	s3Client         *mock_s3.MockClient
	deployer         *mock_deploy.MockDeployer
	cache            *mock_cache.MockCache
	accountingClient *mock_accounting.MockAccountingClient
	preader          *mock_preader.MockReader
	moderationClient *mock_rpc.MockModerationSvcClient
	rsaReader        *mock_rsa.MockKeysReader
	importer         *mock_importer.MockImporter
	dataviewerClient *mock_dataviewer_client.MockDataviewerClient
	multiSyncClient  *mock_multisync.MockClient
	s3Core           *mock_s3.MockCore
	checker          *mock_checker.MockGitCallbackChecker
	xnetClient       *mock_rpc.MockXnetSvcClient
}

var AllMockSet = wire.NewSet(
	wire.Struct(new(mockedComponents), "*"),
	wire.Struct(new(Mocks), "*"),
)

var MockSuperSet = wire.NewSet(
	MockedComponentSet, AllMockSet, MockedStoreSet, MockedGitServerSet, MockedUserSvcSet,
	MockedXnetSvcClientSet, MockedS3Set, MockedS3CoreSet, MockedMultiSyncClientSet, MockedDeployerSet, MockedCacheSet, ProvideTestConfig,
	MockedAccountingClientSet, MockedParquetReaderSet, MockedCheckerSet,
	MockedModerationSvcClientSet, MockedRsaReader, MockedImporterSet, MockedDataviewerClientSet,
	MockedReBACSet,
)

var MockedReBACSet = wire.NewSet(
	mock_rebac.NewMockAuthorizer,
	wire.Bind(new(rebac.Authorizer), new(*mock_rebac.MockAuthorizer)),
)

func NewTestSpaceComponent(
	stores *tests.MockStores,
	repoComponent RepoComponent,
	git gitserver.GitServer,
	deployer deploy.Deployer,
	accountingComponent AccountingComponent,
	config *config.Config,
	userSvcClient rpc.UserSvcClient,
) *spaceComponentImpl {
	return &spaceComponentImpl{
		repoComponent:       repoComponent,
		git:                 git,
		spaceStore:          stores.Space,
		spaceSdkStore:       stores.SpaceSdk,
		spaceResourceStore:  stores.SpaceResource,
		repoStore:           stores.Repo,
		userStore:           stores.User,
		deployer:            deployer,
		publicRootDomain:    config.Space.PublicRootDomain,
		accountingComponent: accountingComponent,
		serverBaseUrl:       config.APIServer.PublicDomain,
		userLikesStore:      stores.UserLikes,
		config:              config,
		userSvcClient:       userSvcClient,
		deployTaskStore:     stores.DeployTask,
		rfs:                 stores.RuntimeFramework,
		clusterInfoStore:    stores.ClusterInfo,
	}
}

func NewTestSpaceResourceComponent(config *config.Config, stores *tests.MockStores, deployer deploy.Deployer, accountComponent AccountingComponent) *spaceResourceComponentImpl {
	return &spaceResourceComponentImpl{
		spaceResourceStore:      stores.SpaceResource,
		scenarioConstraintStore: stores.ScenarioConstraint,
		deployer:                deployer,
		userStore:               stores.User,
		accountComponent:        accountComponent,
		config:                  config,
	}
}

func NewTestMirrorNamespaceMappingComponent(config *config.Config, stores *tests.MockStores) *mirrorNamespaceMappingComponentImpl {
	return &mirrorNamespaceMappingComponentImpl{
		mirrorNamespaceMappingStore: stores.MirrorNamespaceMapping,
		namespaceStore:              stores.Namespace,
	}
}

func NewTestRepoComponent(config *config.Config, stores *tests.MockStores, rpcUser rpc.UserSvcClient, gitServer gitserver.GitServer, tagComponent TagComponent, s3Client s3.Client, deployer deploy.Deployer, cache cache.Cache, accountingComponent AccountingComponent, xnetClient rpc.XnetSvcClient, clusterComponent ClusterComponent, authorizer rebac.Authorizer) *repoComponentImpl {
	return &repoComponentImpl{
		userStore:                      stores.User,
		orgStore:                       stores.Org,
		repoStore:                      stores.Repo,
		repoRelationsStore:             stores.RepoRelation,
		namespaceStore:                 stores.Namespace,
		userSvcClient:                  rpcUser,
		config:                         config,
		git:                            gitServer,
		tagComponent:                   tagComponent,
		s3Client:                       s3Client,
		lfsMetaObjectStore:             stores.LfsMetaObject,
		mirrorStore:                    stores.Mirror,
		mirrorSourceStore:              stores.MirrorSource,
		tokenStore:                     stores.AccessToken,
		syncVersionStore:               stores.SyncVersion,
		runtimeFrameworksStore:         stores.RuntimeFramework,
		deployTaskStore:                stores.DeployTask,
		deployer:                       deployer,
		userResourcesStore:             stores.UserResources,
		clusterInfoStore:               stores.ClusterInfo,
		accountingComponent:            accountingComponent,
		spaceResourceStore:             stores.SpaceResource,
		fileStore:                      stores.File,
		mirrorTaskStore:                stores.MirrorTaskStore,
		argoWorkFlowStore:              stores.Workflow,
		dataviewerStore:                stores.ViewerStore,
		accountSyncQuotaStatementStore: stores.AccountSyncQuotaStatement,
		accountPriceStore:              stores.AccountPrice,
		recomStore:                     stores.Recom,
		xnetClient:                     xnetClient,
		clusterComponent:               clusterComponent,
		repoStatisticsStore:            stores.RepositoryStatistics,
		modelStore:                     stores.Model,
		tagStore:                       stores.Tag,
		upstreamStore:                  stores.Upstream,
		rebac:                          authorizer,
	}
}
