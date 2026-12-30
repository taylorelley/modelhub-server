package component

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

func TestEventComponent_NewEvent(t *testing.T) {
	ctx := context.TODO()
	ec := initializeTestEventComponent(ctx, t)

	ec.mocks.stores.EventMock().EXPECT().BatchSave(ctx, []database.Event{
		{EventID: "e1"},
	}).Return(nil)

	err := ec.NewEvents(ctx, []types.Event{{ID: "e1"}})
	require.Nil(t, err)
}
