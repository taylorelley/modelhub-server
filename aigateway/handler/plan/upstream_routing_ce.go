//go:build !ee && !saas

package plan

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/aigateway/types"
)

func attachUpstreamRoutingFacts(_ *gin.Context, _ *types.RequestMetadata) {}
