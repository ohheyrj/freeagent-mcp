package users

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func registerGetCurrentUser(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_current_user"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the authenticated FreeAgent user's name and resource URL.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := client.GetCurrentUser()
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"user": result}, nil
	})
}
