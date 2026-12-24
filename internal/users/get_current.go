package users

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fausers "github.com/ohheyrj/go-freeagent/users"
)

func registerGetCurrentUser(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_current_user"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the authenticated FreeAgent user's name and resource URL.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fausers.GetCurrent(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"user": result}, nil
	})
}
