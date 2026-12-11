package tools

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type listProjectInput struct {
	View string `json:"view,omitempty"`
}

func registerProjectTools(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_projects",
		Description: "List projects in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, input listProjectInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		projects, err := client.ListProjects(input.View)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_projects", "outcome", "success")
		return nil, map[string]any{"projects": projects}, nil
	})
}
