package callback

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/taylorelley/modelhub-server/api/httpbase"
	"github.com/taylorelley/modelhub-server/api/workflow"
	"github.com/taylorelley/modelhub-server/builder/temporal"
	"github.com/taylorelley/modelhub-server/common/config"
	"github.com/taylorelley/modelhub-server/common/types"
	component "github.com/taylorelley/modelhub-server/component/callback"
	"go.temporal.io/sdk/client"
)

type GitCallbackHandler struct {
	cbc    component.GitCallbackComponent
	config *config.Config
}

func NewGitCallbackHandler(config *config.Config) (*GitCallbackHandler, error) {
	cbc, err := component.NewGitCallback(config)
	if err != nil {
		return nil, err
	}
	cbc.SetRepoVisibility(true)

	return &GitCallbackHandler{cbc: cbc, config: config}, nil
}

func (h *GitCallbackHandler) Handle(c *gin.Context) {
	event := c.Request.Header.Get("X-Gitea-Event")
	switch event {
	case "push":
		h.handlePush(c)
	default:
		slog.ErrorContext(c.Request.Context(), "Unknown git callback event", "event", event)
		httpbase.BadRequest(c, "unknown git callback event:"+event)
	}

}

func (h *GitCallbackHandler) handlePush(c *gin.Context) {
	var req types.GiteaCallbackPushReq
	if err := c.ShouldBindJSON(&req); err != nil {
		slog.ErrorContext(c.Request.Context(), "[git_callback] Bad git callback request format", slog.Any("error", err))
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	// Only the internal Gitaly publisher can delegate packaging to finalize.
	req.Publication = nil
	//start workflow to handle push request
	workflowClient := temporal.GetClient()
	workflowOptions := client.StartWorkflowOptions{
		TaskQueue: workflow.HandlePushQueueName,
	}

	we, err := workflowClient.ExecuteWorkflow(
		c, workflowOptions, workflow.HandlePushWorkflow, &req,
	)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "[git_callback] failed to handle git push callback", slog.Any("error", err), slog.Any("repo_path", req.Repository.FullName))
		httpbase.ServerError(c, err)
		return
	}

	slog.Info("[git_callback] start handle push workflow", slog.String("workflow_id", we.GetID()), slog.Any("repo_path", req.Repository.FullName), slog.String("run_id", we.GetRunID()), slog.Any("req", &req))
	httpbase.OK(c, nil)
}
