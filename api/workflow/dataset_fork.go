//go:build !saas

package workflow

import (
	"context"

	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
)

func DatasetForkWorkflow(ctx context.Context, req types.CreateForkReq, config *config.Config) error {
	// Empty implementation for CE version
	return nil
}
