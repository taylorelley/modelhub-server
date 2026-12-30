//go:build !ee && !saas

package router

import (
	"github.com/gin-gonic/gin"
	bldmq "github.com/taylorelley/modelhub-server/builder/mq"
	"github.com/taylorelley/modelhub-server/common/config"
)

func createAdvancedRoutes(apiGroup *gin.RouterGroup, adminGroup *gin.RouterGroup, config *config.Config, mqFactory bldmq.MessageQueueFactory) error {
	return nil
}
