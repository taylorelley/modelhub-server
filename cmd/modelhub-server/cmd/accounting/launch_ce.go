//go:build !ee && !saas

package accounting

import (
	bldmq "github.com/taylorelley/modelhub-server/builder/mq"
	"github.com/taylorelley/modelhub-server/common/config"
)

func createAdvancedConsumer(cfg *config.Config, mqFactory bldmq.MessageQueueFactory) error {
	return nil
}
