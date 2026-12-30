//go:build !ee && !saas

package cluster

import (
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	v1 "k8s.io/api/core/v1"
)

func collectNodeVXPU(node v1.Node, config *config.Config) []types.VXPU {
	return []types.VXPU{}
}

func collectPodVXPU(pod v1.Pod, config *config.Config) []types.VXPU {
	return []types.VXPU{}
}

func calcSingleNodeXPUMem(nodeRes *types.NodeResourceInfo) *types.NodeResourceInfo {
	return nodeRes
}

// collect mig resource
func collectMIGResources(node v1.Node) map[string]*types.MIGResource {
	migResources := make(map[string]*types.MIGResource)
	return migResources
}

func calcMIGResource(resources v1.ResourceRequirements, migs map[string]*types.MIGResource) {
}
