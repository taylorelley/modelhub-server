//go:build !ee && !saas

package router

import (
	"log/slog"

	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/user/component"
)

// NewCredentialProviderServer is the CE no-op: the substrate credential
// provider is edition-gated (mirrors the api_ce.go stub convention). The
// shared user launch calls this unconditionally; CE builds resolve here and
// start nothing.
func NewCredentialProviderServer(_ *config.Config, _ component.AccessTokenComponent, _ component.UserIdentityResolver) (func(), error) {
	slog.Info("user credential provider unavailable in this edition")
	return func() {}, nil
}
