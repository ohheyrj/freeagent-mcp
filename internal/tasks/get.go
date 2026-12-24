package tasks

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatasks "github.com/ohheyrj/go-freeagent/tasks"
)

// getTaskInput identifies a task by its numeric ID.
type getTaskInput struct {
	TaskID string `json:"task_id" jsonschema:"Numeric task ID returned by list_tasks."`
}

// registerGetTask adds the read-only get_task tool to server.
func registerGetTask(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_task"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent task by ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getTaskInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("task_id", input.TaskID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()

		result, err := fatasks.Get(ctx, client, input.TaskID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"task": result}, nil
	})
}
