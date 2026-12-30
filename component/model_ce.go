//go:build !ee && !saas

package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

func (c *modelComponentImpl) getXnetMigrationProgress(ctx context.Context, repo *database.Repository) int {
	return 0
}

func (c *modelComponentImpl) addOpWeightToModel(ctx context.Context, repoIDs []int64, resModels []*types.Model) {
}

func modelRunUpdateDeployRepo(dp types.DeployRequest, req types.ModelRunReq) types.DeployRequest {
	return dp
}
