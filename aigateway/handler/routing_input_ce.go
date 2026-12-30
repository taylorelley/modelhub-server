//go:build !ee && !saas

package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/taylorelley/modelhub-server/aigateway/types"
)

func handleRoutingInputPlanError(c *gin.Context, p *types.RequestPlan, err error) bool { return false }

func (h *OpenAIHandlerImpl) retainAutoRoutingBody(string) bool { return false }

func routingRequestErrorMessage(err error, fallback string) string { return fallback }
