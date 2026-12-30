package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/types"
)

type ModelTreeComponent interface {
	GetModelTree(ctx context.Context, currentUser, namespace, name string) (*types.ModelTree, error)
	ProcessModelTree(ctx context.Context, relations []*types.ModelNode, currentRepo database.Repository)
	ScanModelTree(ctx context.Context, req types.ScanModelTreeParams) error
}
