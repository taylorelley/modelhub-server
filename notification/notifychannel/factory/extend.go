//go:build !ee && !saas

package factory

import (
	"github.com/taylorelley/modelhub-server/common/config"
)

func extendChannels(_ *config.Config, _ Factory) {
}
