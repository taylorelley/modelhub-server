//go:build !saas

package component

import (
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
)

// userVerifyEditionAPI keeps external identity operations out of non-SaaS editions.
type userVerifyEditionAPI interface{}

type userVerifyEdition struct{}

func (uv *userVerifyEdition) initVerifyEdition(*config.Config) error        { return nil }
func (uv *userVerifyEdition) afterVerifyUpdated(types.VerifyStatus, string) {}
