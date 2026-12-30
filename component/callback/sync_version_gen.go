package callback

import (
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/filter"
	"github.com/taylorelley/modelhub-server/common/types"
)

type SyncVersionGenerator interface {
	GenSyncVersion(req *types.GiteaCallbackPushReq) error
}

type syncVersionGeneratorImpl struct {
	multiSyncStore database.MultiSyncStore
	ruleStore      database.RuleStore
	repoStore      database.RepoStore
	repoFilter     filter.RepoFilter
}

func NewSyncVersionGenerator(config *config.Config) *syncVersionGeneratorImpl {
	return &syncVersionGeneratorImpl{
		multiSyncStore: database.NewMultiSyncStore(),
		ruleStore:      database.NewRuleStore(),
		repoStore:      database.NewRepoStore(),
		repoFilter:     filter.NewRepoFilter(config),
	}
}
