package activity

import (
	"context"
	"fmt"

	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	"github.com/taylorelley/modelhub-server/user/component"
	"github.com/taylorelley/modelhub-server/user/workflow/common"
	"go.temporal.io/sdk/activity"
)

func DeleteUserAndRelations(ctx context.Context, user common.User, config *config.Config) error {
	logger := activity.GetLogger(ctx)
	logger.Info("delete user and relations start", "username", user.Username, "operator", user.Operator)
	userComponent, err := component.NewUserComponent(config)
	if err != nil {
		return fmt.Errorf("failed to create user component, error: %w", err)
	}
	return userComponent.Delete(ctx, user.Operator, user.Username)
}

func SoftDeleteUserAndRelations(ctx context.Context, user common.User, req types.CloseAccountReq, config *config.Config) error {
	logger := activity.GetLogger(ctx)
	logger.Info("delete user and relations start", "username", user.Username, "operator", user.Operator)
	userComponent, err := component.NewUserComponent(config)
	if err != nil {
		return fmt.Errorf("failed to create user component, error: %w", err)
	}
	return userComponent.SoftDelete(ctx, user.Operator, user.Username, req)
}
