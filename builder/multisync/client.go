package multisync

import (
	"context"
	"fmt"
	"strings"

	"github.com/taylorelley/modelhub-server/builder/rpc"
	"github.com/taylorelley/modelhub-server/common/types"
)

type Client interface {
	MCPServerInfo(ctx context.Context, v types.SyncVersion) (*types.MCPServer, error)
	SkillInfo(ctx context.Context, v types.SyncVersion) (*types.Skill, error)
}

// NewClient returns a client for the metadata API of another ModelHub-compatible hub.
func NewClient(endpoint string, accessToken string) Client {
	if endpoint == "" {
		return &commonClient{}
	}
	var opts []rpc.RequestOption
	if accessToken != "" {
		opts = append(opts, rpc.AuthWithApiKey(accessToken))
	}
	return &commonClient{rpcClient: rpc.NewHttpClient(endpoint, opts...)}
}

type commonClient struct {
	rpcClient *rpc.HttpClient
}

func (c *commonClient) MCPServerInfo(ctx context.Context, v types.SyncVersion) (*types.MCPServer, error) {
	namespace, name, _ := strings.Cut(v.RepoPath, "/")
	url := fmt.Sprintf("/api/v1/mcps/%s/%s?need_multi_sync=true", namespace, name)
	var res types.MCPServerResponse
	err := c.rpcClient.Get(ctx, url, &res)
	if err != nil {
		return nil, fmt.Errorf("failed to get mcpserver info, cause: %w", err)
	}
	return &res.Data, nil
}

func (c *commonClient) SkillInfo(ctx context.Context, v types.SyncVersion) (*types.Skill, error) {
	namespace, name, _ := strings.Cut(v.RepoPath, "/")
	url := fmt.Sprintf("/api/v1/skills/%s/%s?need_multi_sync=true", namespace, name)
	var res struct {
		Data types.Skill `json:"data"`
	}
	err := c.rpcClient.Get(ctx, url, &res)
	if err != nil {
		return nil, fmt.Errorf("failed to get skill info, cause: %w", err)
	}
	return &res.Data, nil
}
