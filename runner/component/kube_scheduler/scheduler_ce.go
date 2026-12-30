//go:build !saas && !ee

package kube_scheduler

import "github.com/taylorelley/modelhub-server/common/types"

func NewApplier(config *types.Scheduler) Applier {
	return &DefaultOpApplier{}
}
