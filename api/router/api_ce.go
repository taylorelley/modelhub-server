//go:build !ee && !saas

package router

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/api/handler"
	"github.com/taylorelley/modelhub-server/api/middleware"
	bldmq "github.com/taylorelley/modelhub-server/builder/mq"
	"github.com/taylorelley/modelhub-server/common/config"
)

// registerEditionDeprecatedRoutes leaves the shared retirement list unchanged in CE.
func registerEditionDeprecatedRoutes(_ *gin.RouterGroup) {}

func addBatchMirrorRoutes(_ *gin.RouterGroup, _ *handler.MirrorHandler) {}

func useAdvancedMiddleware(r *gin.Engine, config *config.Config) {}

// addOrganizationKeyMemberRoutes leaves member binding lookup unavailable in CE.
func addOrganizationKeyMemberRoutes(_ *gin.RouterGroup, _ middleware.MiddlewareCollection, _ *handler.InternalServiceProxyHandler) {
}

// addOrgRoutes registers edition-specific hierarchy organization routes.
func addOrgRoutes(_ *gin.RouterGroup, _ middleware.MiddlewareCollection, _ *config.Config) error {
	return nil
}

func createAdvancedRoutes(_ *gin.RouterGroup, _ middleware.MiddlewareCollection, _ *config.Config, _ bldmq.MessageQueueFactory) error {
	return nil
}

func createExtendedUserRoutes(apiGroup *gin.RouterGroup, middlewareCollection middleware.MiddlewareCollection, userProxyHandler *handler.InternalServiceProxyHandler) {
}

func createXnetRoutes(_ *gin.Engine, _ middleware.MiddlewareCollection, _ *config.Config) error {
	return nil
}

// createCSGRelayRoutes leaves the CSGRelay proxy disabled in CE.
func createCSGRelayRoutes(_ *gin.RouterGroup, _ middleware.MiddlewareCollection, _ *config.Config) error {
	return nil
}

// createComputingRoutes leaves advanced compute administration disabled in CE.
func createComputingRoutes(_ *gin.RouterGroup, _ middleware.MiddlewareCollection, _ *handler.ClusterHandler) error {
	return nil
}

func createAccountClosureRoutes(apiGroup *gin.RouterGroup, middlewareCollection middleware.MiddlewareCollection, userProxyHandler *handler.InternalServiceProxyHandler) {
	apiGroup.DELETE("/user/:username/close_account", middlewareCollection.Auth.NeedLogin, userProxyHandler.Proxy)
}
