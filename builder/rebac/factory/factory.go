// Package factory assembles the ReBAC Provider and Authorizer.
package factory

import (
	"github.com/taylorelley/modelhub-server/builder/rebac"
	"github.com/taylorelley/modelhub-server/builder/rebac/openfga"
)

// NewAuthorizer creates the ReBAC Authorizer backed by an in-process OpenFGA server.
func NewAuthorizer() (rebac.Authorizer, error) {
	provider, err := openfga.NewDefaultProvider()
	if err != nil {
		return nil, err
	}
	return rebac.NewAuthorizer(provider)
}
