package creditnotereconciliations

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"freeagent-mcp/internal/dates"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fareconciliations "github.com/ohheyrj/go-freeagent/creditnotereconciliations"
)

// listInput filters reconciliations. Omit all fields to list every reconciliation.
type listInput struct {
	FromDate     string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format."`
	ToDate       string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format."`
	UpdatedSince string `json:"updated_since,omitempty" jsonschema:"Only return reconciliations updated since this RFC 3339 timestamp, e.g. 2026-12-01T09:00:00Z."`
}

func registerListReconciliations(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_credit_note_reconciliations"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent credit note reconciliations, optionally filtered by date range or last update time.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}
		if input.UpdatedSince != "" {
			if _, err := time.Parse(time.RFC3339, input.UpdatedSince); err != nil {
				return nil, nil, fmt.Errorf("updated_since must be a valid RFC 3339 timestamp: %w", err)
			}
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := fareconciliations.List(ctx, client, fareconciliations.ListOptions{
			FromDate:     input.FromDate,
			ToDate:       input.ToDate,
			UpdatedSince: input.UpdatedSince,
		})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"credit_note_reconciliations": result}, nil
	})
}
