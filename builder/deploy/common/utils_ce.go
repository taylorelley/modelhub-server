//go:build !saas && !ee

package common

import "github.com/taylorelley/modelhub-server/common/types"

func GenerateScheduler(VXPUConfig map[string]string) *types.Scheduler {
	return nil
}
