//go:build !ee && !saas

package workflow

import (
	"github.com/taylorelley/modelhub-server/common/types"
	"go.temporal.io/sdk/workflow"
)

func submitSecurityScanFromPush(_ workflow.Context, _ *types.GiteaCallbackPushReq) error { return nil }
