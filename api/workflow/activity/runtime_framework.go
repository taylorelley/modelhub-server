package activity

import (
	"context"

	"github.com/taylorelley/modelhub-server/common/types"
)

func (a *Activities) RuntimeFrameworkScan(ctx context.Context, req types.RuntimeFrameworkModels) error {
	return a.rftScanner.ScanAllModels(ctx, req.ScanType)
}
