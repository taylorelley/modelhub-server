//go:build !ee && !saas

package executors

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/store/database"
)

func (k *kserviceExecutorImpl) reconcileDeletedSandbox(context.Context, *database.Deploy) (bool, error) {
	return false, nil
}
