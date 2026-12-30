//go:build !saas

package component

import "github.com/taylorelley/modelhub-server/common/types"

func expectedIndexMultiSource(paths types.MultiSource) types.MultiSource {
	return paths
}
