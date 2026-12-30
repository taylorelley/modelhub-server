//go:build !ee && !saas

package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/store/database"
)

func SyncAgentTemplateSensitiveCheckResult(context.Context, *database.Repository, database.AgentTemplateStore, database.RepoFileCheckStore) error {
	return nil
}
