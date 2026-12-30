//go:build !ee && !saas

package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/importer"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
)

type importComponentImpl struct {
	repoStore database.RepoStore
	userStore database.UserStore
	importer  importer.Importer
}

// NewImportComponent returns the CE import component stub.
func NewImportComponent(config *config.Config) (ImportComponent, error) {
	c := &importComponentImpl{}
	return c, nil
}

func (c *importComponentImpl) Import(ctx context.Context, req types.ImportReq) (*types.ImportResp, error) {
	return nil, nil
}

func (c *importComponentImpl) ImportStatus(ctx context.Context, req types.ImportStatusReq) (*types.ImportStatusResp, error) {
	return nil, nil
}

func (c *importComponentImpl) GetGitlabRepos(ctx context.Context, req *types.GetGitlabReposReq) ([]types.RemoteRepository, error) {
	return nil, nil
}
