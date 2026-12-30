//go:build !ee && !saas

package workflow

import (
	"go.temporal.io/sdk/workflow"

	"github.com/taylorelley/modelhub-server/common/types"
)

func ScanModelTreeWorkflow(ctx workflow.Context, req types.ScanModelTreeParams) error {
	return nil
}
