package users

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fausers "github.com/ohheyrj/go-freeagent/users"
)

func registerListUsers(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_users",
		Description: "List users in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		users, err := fausers.List(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_users", "outcome", "success")

		return nil, map[string]any{"users": users}, nil
	})
}
