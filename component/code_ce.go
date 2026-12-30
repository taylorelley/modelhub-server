//go:build !saas && !ee

package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/common/types"
)

func (c *codeComponentImpl) addOpWeightToCodes(ctx context.Context, repoIDs []int64, resCodes []*types.Code) {
}
