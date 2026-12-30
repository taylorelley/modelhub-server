//go:build !ee && !saas

package router

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/api/middleware"
	"github.com/taylorelley/modelhub-server/common/config"
)

func extendRoutes(_ *gin.RouterGroup, _ *gin.RouterGroup, _ *gin.RouterGroup, _ middleware.MiddlewareCollection, _ *config.Config) (func(), error) {
	return nil, nil
}
