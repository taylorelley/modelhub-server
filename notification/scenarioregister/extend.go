//go:build !ee && !saas

package scenarioregister

import (
	"github.com/taylorelley/modelhub-server/notification/scenariomgr"
)

func extend(_ *scenariomgr.DataProvider) {
}
