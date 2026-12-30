//go:build !saas

package router

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/aigateway/handler"
	"github.com/taylorelley/modelhub-server/api/middleware"
)

// createAdminTokenPlanModelRoutes leaves subscription administration unavailable outside SaaS.
func createAdminTokenPlanModelRoutes(_ *gin.RouterGroup, _ middleware.MiddlewareCollection, _ *handler.OpenAIHandlerImpl, _ gin.HandlerFunc) {
}
