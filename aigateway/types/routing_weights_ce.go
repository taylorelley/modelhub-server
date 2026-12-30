//go:build !ee && !saas

package types

import common "github.com/taylorelley/modelhub-server/common/types"

func extractRoutingWeights(data []byte) ([]byte, *common.RoutingWeights, error) {
	return data, nil, nil
}
