package workflow

import (
	"time"

	"github.com/taylorelley/modelhub-server/common/types"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func ScanRepoIndustryTagsWorkflow(ctx workflow.Context, req types.ScanRepoIndustryTagsReq) error {
	options := workflow.ActivityOptions{
		StartToCloseTimeout: time.Hour,
		RetryPolicy: &temporal.RetryPolicy{
			MaximumAttempts: 3,
		},
	}

	actCtx := workflow.WithActivityOptions(ctx, options)
	return workflow.ExecuteActivity(actCtx, activities.ScanRepoIndustryTags, req).Get(ctx, nil)
}
