package expenses

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"freeagent-mcp/internal/dates"
	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faexpenses "github.com/ohheyrj/go-freeagent/expenses"
)

type listInput struct {
	View         string `json:"view,omitempty" jsonschema:"Filter expenses by recent or recurring. Omit to use FreeAgent's default view."`
	FromDate     string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format."`
	ToDate       string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format."`
	UpdatedSince string `json:"updated_since,omitempty" jsonschema:"Only return expenses updated since this ISO 8601 timestamp, e.g. 2026-12-01T09:00:00Z."`
	ProjectID    string `json:"project_id,omitempty" jsonschema:"Numeric project ID returned by list_projects."`
}

// registerListExpenses adds list_expenses, which returns all matching pages under expenses.
func registerListExpenses(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_expenses"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent expenses with optional filters for view, date range, last update timestamp and project.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}

		if input.ProjectID != "" {
			if err := ids.ValidatePositive("project_id", input.ProjectID); err != nil {
				return nil, nil, err
			}
		}

		if input.UpdatedSince != "" {
			if _, err := time.Parse(time.RFC3339, input.UpdatedSince); err != nil {
				return nil, nil, fmt.Errorf("updated_since must be a valid ISO 8601 timestamp: %w", err)
			}
		}

		opts := faexpenses.ListOptions{
			View:         input.View,
			ToDate:       input.ToDate,
			FromDate:     input.FromDate,
			UpdatedSince: input.UpdatedSince,
			ProjectID:    input.ProjectID,
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := faexpenses.List(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"expenses": result}, nil
	})
}
