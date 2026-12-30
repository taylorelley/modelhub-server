package trace

import (
	"testing"

	"github.com/grafana/sigil-sdk/go/sigil"
	"github.com/stretchr/testify/require"

	aigatewaytypes "github.com/taylorelley/modelhub-server/aigateway/types"
	commontypes "github.com/taylorelley/modelhub-server/common/types"
)

func TestCaptureForKeepsEdgeRequestsMetadataOnly(t *testing.T) {
	tracer := &sigilTracer{contentCapture: sigil.ContentCaptureModeFull}
	require.Equal(t, sigil.ContentCaptureModeMetadataOnly,
		tracer.captureFor(aigatewaytypes.GenerationStart{Provider: commontypes.EdgeServingProvider}))
	require.Equal(t, sigil.ContentCaptureModeFull,
		tracer.captureFor(aigatewaytypes.GenerationStart{Provider: "openai"}))
}
