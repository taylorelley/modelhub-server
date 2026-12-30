//go:build !ee && !saas

package plan

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/aigateway/types"
)

func prepareAutoProfileHeader(c *gin.Context, meta *types.RequestMetadata, _ bool) (string, error) {
	c.Request.Header.Del(types.HeaderRouterAutoProfile)
	meta.Headers.Del(types.HeaderRouterAutoProfile)
	return "", nil
}
