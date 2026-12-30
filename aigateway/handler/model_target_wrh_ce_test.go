//go:build !ee && !saas

package handler

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/taylorelley/modelhub-server/aigateway/component/router"
	"github.com/taylorelley/modelhub-server/aigateway/types"
	commontypes "github.com/taylorelley/modelhub-server/common/types"
)

func TestResolveEndpointModelTargetWeightedRendezvousCEFallback(t *testing.T) {
	tester, _, _ := setupTest(t)
	model := &types.Model{
		BaseModel: types.BaseModel{ID: "model"},
		Upstreams: []commontypes.UpstreamConfig{
			{ID: 1, URL: "https://a.example", ModelName: "a", Enabled: true, Weight: 1},
			{ID: 2, URL: "https://b.example", ModelName: "b", Enabled: true, Weight: 100},
		},
		RoutingPolicy: commontypes.RoutingPolicy{Strategy: router.RoutingStrategyWeightedRendezvous},
	}
	result, err := tester.handler.resolveEndpointModelTarget(context.Background(), endpointTargetResolveInput{
		Model: model, ModelID: model.ID, Headers: http.Header{"X-Session-Id": {"session"}},
		TargetReq: &commontypes.EndpointReq{},
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, result.Upstream.ID)
	require.Equal(t, "https://a.example", result.Target)
}
