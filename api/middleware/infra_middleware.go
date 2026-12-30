package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/builder/instrumentation"
	"github.com/taylorelley/modelhub-server/common/config"
)

func SetInfraMiddleware(r *gin.Engine, config *config.Config, serviceName string) {
	r.Use(Recovery())
	instrumentation.SetupOtelMiddleware(r, config, serviceName)
	r.Use(Log())
	r.Use(Request())

	// Unified health check
	// Since readinessProbe cannot send a head request, use the get method
	if serviceName != instrumentation.RProxy {
		r.GET("/healthz", func(ctx *gin.Context) {
			ctx.Status(http.StatusOK)
		})
	}
}
