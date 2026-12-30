package component

import (
	"github.com/taylorelley/modelhub-server/builder/git/gitserver"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

type UpdateRepoDescriptionFromReadmeReq struct {
	RepoStore         database.RepoStore
	GitServer         gitserver.GitServer
	PromptPrefixStore database.PromptPrefixStore
	LLMConfigStore    database.LLMConfigStore
	RepoType          types.RepositoryType
	Namespace         string
	Name              string
	Ref               string
}

type RepoDescriptionUpdateStatus string

const (
	RepoDescriptionSkipped RepoDescriptionUpdateStatus = "skipped"
	RepoDescriptionUpdated RepoDescriptionUpdateStatus = "updated"
)
