package activity

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/taylorelley/modelhub-server/builder/store/database"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	servercomponent "github.com/taylorelley/modelhub-server/component"
	"github.com/taylorelley/modelhub-server/moderation/component"
	"go.temporal.io/sdk/activity"
)

// GenRepoFileList generates repository file records for a given repository.
// This function is an activity that can be used in a workflow.
func GenRepoFileList(ctx context.Context, repo *database.Repository, config *config.Config) error {
	logger := activity.GetLogger(ctx)
	logger.Info("gen repo files start", "repo_path", repo.Path)
	rfc, err := component.NewRepoFileComponent(config)
	if err != nil {
		return fmt.Errorf("failed to create repo file component, error: %w", err)
	}
	return rfc.GenRepoFileRecords(ctx, repo)
}

func CheckRepoFiles(ctx context.Context, repo *database.Repository, config *config.Config) error {
	logger := activity.GetLogger(ctx)
	logger.Info("check repo files start", "repo_path", repo.Path, "is_private", repo.Private)

	rc, err := component.NewRepoComponent(config)
	if err != nil {
		return fmt.Errorf("failed to create repo component, error: %w", err)
	}
	err = rc.CheckRepoFiles(ctx, repo.ID, component.CheckOption{})
	if err != nil {
		logger.Error("check repo files failed", "error", err, "repo_path", repo.Path)
		return err
	}
	logger.Info("check repo files complete", "repo_path", repo.Path)
	return nil
}

// RepoSensitiveCheckPending updates the sensitive check status of a repository to pending.
// This function is an activity that can be used in a workflow.
func RepoSensitiveCheckPending(ctx context.Context, repo *database.Repository, config *config.Config) error {
	logger := activity.GetLogger(ctx)
	logger.Info("set repo sensitive check status to pending start", "path", repo.Path)
	rc, err := component.NewRepoComponent(config)
	if err != nil {
		return fmt.Errorf("failed to create repo component, error: %w", err)
	}
	if err := rc.UpdateRepoSensitiveCheckStatus(ctx, repo.ID, types.SensitiveCheckPending); err != nil {
		return err
	}
	repo.SensitiveCheckStatus = types.SensitiveCheckPending
	if err := servercomponent.SyncAgentTemplateSensitiveCheckResult(ctx, repo, database.NewAgentTemplateStore(), database.NewRepoFileCheckStore()); err != nil {
		slog.WarnContext(ctx, "failed to sync agent template sensitive check pending status", "error", err, "repo_path", repo.Path)
	}
	return nil
}

func DetectRepoSensitiveCheckStatus(ctx context.Context, repo *database.Repository, config *config.Config) error {
	logger := activity.GetLogger(ctx)
	logger.Info("detect repo sensitive check status start", "repo_path", repo.Path)
	rfc, err := component.NewRepoFileComponent(config)
	if err != nil {
		return fmt.Errorf("failed to create repo file component, error: %w", err)
	}
	// TODO: handle other branches
	status, err := rfc.DetectRepoSensitiveCheckStatus(ctx, repo.ID, repo.DefaultBranch)
	if err != nil {
		return err
	}
	repo.SensitiveCheckStatus = status
	if err := servercomponent.SyncAgentTemplateSensitiveCheckResult(ctx, repo, database.NewAgentTemplateStore(), database.NewRepoFileCheckStore()); err != nil {
		slog.WarnContext(ctx, "failed to sync agent template sensitive check result", "error", err, "repo_path", repo.Path)
	}
	return nil
}
