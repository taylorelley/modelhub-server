//go:build !ee && !saas

package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/store/database"
)

// syncAgentTemplatesAfterPathChange is a no-op: agent templates are an EE/SaaS feature.
func (c *repoComponentImpl) syncAgentTemplatesAfterPathChange(_ context.Context, _ *database.Repository, _ string) {
}
