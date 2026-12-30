//go:build !ee && !saas

package handler

import "github.com/taylorelley/modelhub-server/common/config"

func (h *OpenAIHandlerImpl) configureUpstreamLoadRouter(_ *config.Config) {}
