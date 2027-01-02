package tasks

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatasks "github.com/ohheyrj/go-freeagent/tasks"
)

// createTaskInput requires a project and a task name.
type createTaskInput struct {
	ProjectID     string                `json:"project_id" jsonschema:"Numeric project ID from list_projects."`
	Name          string                `json:"name"`
	Status        fatasks.Status        `json:"status,omitempty" jsonschema:"Active, Completed or Hidden."`
	IsBillable    *bool                 `json:"is_billable,omitempty"`
	BillingRate   string                `json:"billing_rate,omitempty" jsonschema:"Decimal string in the project currency, per billing_period."`
	BillingPeriod fatasks.BillingPeriod `json:"billing_period,omitempty" jsonschema:"Unit for billing_rate: hour or day."`
}

// registerCreateTask adds create_task. FreeAgent may return only the new task's URL.
func registerCreateTask(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_task"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a task in a FreeAgent project. Takes effect immediately.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createTaskInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("project_id", input.ProjectID); err != nil {
			return nil, nil, err
		}
		rate, err := inputs.Decimal("billing_rate", input.BillingRate)
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		task, err := fatasks.Create(ctx, client, input.ProjectID, fatasks.CreateOptions{
			Name:          input.Name,
			Status:        input.Status,
			IsBillable:    input.IsBillable,
			BillingRate:   rate,
			BillingPeriod: input.BillingPeriod,
		})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"task": task}, nil
	})
}
