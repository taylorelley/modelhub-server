package component

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

func TestMultiSyncComponent_More(t *testing.T) {
	ctx := context.TODO()
	mc := initializeTestMultiSyncComponent(ctx, t)

	mc.mocks.stores.MultiSyncMock().EXPECT().GetAfter(ctx, int64(1), int64(10)).Return(
		[]database.SyncVersion{{Version: 2}}, nil,
	)

	data, err := mc.More(ctx, 1, 10)
	require.Nil(t, err)
	require.Equal(t, []types.SyncVersion{
		{Version: 2},
	}, data)
}
