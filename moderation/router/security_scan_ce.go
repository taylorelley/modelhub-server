//go:build !ee && !saas

package router

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
)

func registerSecurityScanRoutes(_ *gin.RouterGroup, _ *gin.RouterGroup, _ *config.Config, _ gin.HandlerFunc, _ func(...types.AdminPermission) gin.HandlerFunc) error {
	return nil
}
