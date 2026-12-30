package component

import (
	"context"
	"fmt"

	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

type multiSyncComponentImpl struct {
	multiSyncStore database.MultiSyncStore
}

type MultiSyncComponent interface {
	More(ctx context.Context, cur int64, limit int64) ([]types.SyncVersion, error)
}

// NewMultiSyncComponent serves this hub's published versions to other hubs that mirror it.
func NewMultiSyncComponent() MultiSyncComponent {
	return &multiSyncComponentImpl{multiSyncStore: database.NewMultiSyncStore()}
}

func (c *multiSyncComponentImpl) More(ctx context.Context, cur int64, limit int64) ([]types.SyncVersion, error) {
	dbVersions, err := c.multiSyncStore.GetAfter(ctx, cur, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get sync versions after %d from db: %w", cur, err)
	}
	var versions []types.SyncVersion
	for _, v := range dbVersions {
		versions = append(versions, types.SyncVersion{
			Version:        v.Version,
			SourceID:       v.SourceID,
			RepoPath:       v.RepoPath,
			RepoType:       v.RepoType,
			LastModifyTime: v.LastModifiedAt,
			ChangeLog:      v.ChangeLog,
		})
	}
	return versions, nil
}
