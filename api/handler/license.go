package handler

import (
	"fmt"

	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/component"
)

type LicenseHandler struct {
	lc component.LicenseComponent
}

func NewLicenseHandler(config *config.Config) (*LicenseHandler, error) {
	lc, err := component.NewLicenseComponent(config)
	if err != nil {
		return nil, fmt.Errorf("fail to create license component, err: %w", err)
	}
	lc = component.NewSharedCachedLicenseComponentWithKey(config, lc)
	return &LicenseHandler{lc: lc}, nil
}
