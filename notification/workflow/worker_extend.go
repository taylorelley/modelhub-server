//go:build !ee && !saas

package workflow

import (
	"github.com/taylorelley/modelhub-server/builder/temporal"
	"github.com/taylorelley/modelhub-server/common/config"
)

func extendWorker(_ *config.Config, _ temporal.Client) {
}
