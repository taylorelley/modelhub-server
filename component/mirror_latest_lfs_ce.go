//go:build !ee && !saas

package component

import (
	"context"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

func (m *mirrorComponentImpl) initLatestLFSReady() {}
func (m *mirrorComponentImpl) populateLatestLFSReady(context.Context, int64, *database.Mirror, *types.Mirror) error {
	return nil
}
