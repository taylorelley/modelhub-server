//go:build !ee && !saas

package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/common/types"
)

func canPublishScenario(_ *gin.Context, _ types.MessageScenario) bool {
	return true
}
