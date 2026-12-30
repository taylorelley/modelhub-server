package imagebuilder

import (
	"context"

	"github.com/taylorelley/modelhub-server/common/types"
)

type Builder interface {
	Build(context.Context, *types.ImageBuilderRequest) error
	Stop(context.Context, types.ImageBuildStopReq) error
}
