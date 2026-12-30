//go:build !saas && !ee

package component

import (
	"context"
	"errors"

	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
)

// substrateAvailable is false in CE: Agent Substrate is an EE/SaaS feature
// and CE never registers its routes.
func substrateAvailable(_ *config.Config, _ types.ClusterMode) bool {
	return false
}

func (c *clusterComponentImpl) LabelNode(ctx context.Context, req *types.NodeLabel) error {
	return errors.New("LabelNode is not supported in CE version")
}
