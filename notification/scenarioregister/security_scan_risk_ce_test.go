//go:build !ee && !saas

package scenarioregister

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	"github.com/taylorelley/modelhub-server/notification/scenariomgr"
)

func TestSecurityScanRiskScenarioAbsentInCE(t *testing.T) {
	Register(scenariomgr.NewDataProvider(nil, &config.Config{}))
	_, registered := scenariomgr.GetScenario(types.MessageScenarioSecurityScanRisk)
	require.False(t, registered)
}
