package database_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/taylorelley/modelhub-server/builder/store/database"
)

func TestAIGatewayReasoningProfileStoreRejectsUninitializedDB(t *testing.T) {
	store := database.NewAIGatewayReasoningProfileStoreWithDB(nil)
	_, err := store.List(context.Background())
	require.ErrorContains(t, err, "not initialized")
}
