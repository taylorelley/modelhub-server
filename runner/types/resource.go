package types

import (
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

type GeneratedResources struct {
	ResourceRequirements map[corev1.ResourceName]resource.Quantity
	NodeSelector         map[string]string
	NodeAffinity         *corev1.NodeAffinity
	Tolerations          []corev1.Toleration
}

type ResourceGeneratorParams struct {
	Hardware  types.HardWare
	Nodes     []types.Node
	DeployExt types.DeployExtend
	Config    *config.Config
}
