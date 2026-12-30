//go:build !saas && !ee

package imagerunner

import (
	"context"
	"github.com/taylorelley/modelhub-server/common/types"
)

func (h *RemoteRunner) LabelNode(ctx context.Context, req *types.NodeLabel) error {
	return nil
}
