//go:build !ee && !saas

package component

import (
	"context"
	"github.com/taylorelley/modelhub-server/aigateway/types"
)

func ObserveRouteCall(ctx context.Context, target types.RouteCallTarget, body []byte) *RouteCallObservation {
	return &RouteCallObservation{}
}
