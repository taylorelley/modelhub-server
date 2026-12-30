//go:build !ee && !saas

package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

// deleteDirectRepositoryAuthorizations preserves the CE edition's cleanup boundary.
func deleteDirectRepositoryAuthorizations(context.Context, database.RepositoryAuthorizationStore, types.RepoAuthSubjectType, int64) error {
	return nil
}
