package tools

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatasks "github.com/ohheyrj/go-freeagent/tasks"
)

type listTasksInput struct {
	ProjectID string `json:"project_id,omitempty"`
}

func registerTaskTools(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_tasks",
		Description: "List tasks in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listTasksInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		tasks, err := fatasks.List(ctx, client, input.ProjectID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_tasks", "outcome", "success")
		return nil, map[string]any{"tasks": tasks}, nil
	})
}
