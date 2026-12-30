//go:build !ee && !saas

package callback

import (
	"github.com/taylorelley/modelhub-server/common/types"
)

func (g *syncVersionGeneratorImpl) GenSyncVersion(req *types.GiteaCallbackPushReq) error {
	return nil
}
