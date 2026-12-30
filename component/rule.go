//go:build !ee && !saas

package component

import (
	"context"

	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
)

type RuleComponent interface {
	MultiSync(ctx context.Context) (types.Rule, error)
	Update(ctx context.Context, req types.UpdateRuleReq) (types.Rule, error)
}

type ruleComponentImpl struct {
	ruleStore database.RuleStore
}

func NewRuleComponent(config *config.Config) RuleComponent {
	return &ruleComponentImpl{
		ruleStore: database.NewRuleStore(),
	}
}

func (r *ruleComponentImpl) MultiSync(ctx context.Context) (types.Rule, error) {
	return types.Rule{}, nil
}

func (r *ruleComponentImpl) Update(ctx context.Context, req types.UpdateRuleReq) (types.Rule, error) {
	return types.Rule{}, nil
}
