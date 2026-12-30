//go:build !ee && !saas

package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/common/types"
)

func (c *notificationComponentImpl) publishEditionMessage(_ context.Context, _ types.ScenarioMessage) (bool, error) {
	return false, nil
}
