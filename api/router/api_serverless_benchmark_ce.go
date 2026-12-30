//go:build !ee && !saas

package router

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/api/handler"
	"github.com/taylorelley/modelhub-server/api/middleware"
)

//nolint:unused
func initServerlessBenchmarkHooks() {}

func registerServerlessBenchmarkRoutes(
	modelsServerlessGroup *gin.RouterGroup,
	middlewareCollection middleware.MiddlewareCollection,
	repoCommonHandler *handler.RepoHandler,
) {
}
