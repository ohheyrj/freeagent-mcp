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

// updateTaskInput describes a partial update. Nil fields stay unchanged.
type updateTaskInput struct {
	getTaskInput
	Name          *string                `json:"name,omitempty"`
	Status        *fatasks.Status        `json:"status,omitempty" jsonschema:"Active, Completed or Hidden."`
	IsBillable    *bool                  `json:"is_billable,omitempty"`
	BillingRate   *string                `json:"billing_rate,omitempty" jsonschema:"Decimal string in the project currency, per billing_period."`
	BillingPeriod *fatasks.BillingPeriod `json:"billing_period,omitempty" jsonschema:"Unit for billing_rate: hour or day."`
}

// registerUpdateTask adds update_task. The SDK rejects an update with no fields.
func registerUpdateTask(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_task"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent task immediately. Supply at least one field to change. Omitted fields stay unchanged.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateTaskInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("task_id", input.TaskID); err != nil {
			return nil, nil, err
		}
		rate, err := inputs.OptionalDecimal("billing_rate", input.BillingRate)
		if err != nil {
			return nil, nil, err
		}
		opts := fatasks.UpdateOptions{
			Name:          input.Name,
			Status:        input.Status,
			IsBillable:    input.IsBillable,
			BillingRate:   rate,
			BillingPeriod: input.BillingPeriod,
		}
		mu.Lock()
		defer mu.Unlock()
		if err := fatasks.Update(ctx, client, input.TaskID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "task_id": input.TaskID}, nil
	})
}
