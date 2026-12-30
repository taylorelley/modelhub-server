//go:build !ee && !saas

package handler

import (
	"github.com/taylorelley/modelhub-server/aigateway/component/pii"
	"github.com/taylorelley/modelhub-server/common/config"
)

// newPIIMasker returns the inert CE masker: PII masking ships in the
// EE/SAAS editions only.
func newPIIMasker(cfg *config.Config) pii.PIIMasker {
	return pii.NewPIIMasker(cfg, nil)
}
