package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/api/httpbase"
	"github.com/taylorelley/modelhub-server/version"
)

type VersionHandler struct {
}

func NewVersionHandler() *VersionHandler {
	return &VersionHandler{}
}

func (h *VersionHandler) Version(ctx *gin.Context) {
	httpbase.OK(ctx, gin.H{
		"version": version.ModelhubAPIVersion,
		"commit":  version.GitRevision,
	})
}
