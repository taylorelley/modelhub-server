//go:build !ee && !saas

package anthropic

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/aigateway/types"
)

func handleRoutingInputPlanError(c *gin.Context, p *types.RequestPlan, err error) bool { return false }
