package creditnotes

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facreditnotes "github.com/ohheyrj/go-freeagent/creditnotes"
)

// listInput filters and orders credit notes. Omit all fields to list every credit note.
type listInput struct {
	View         string `json:"view,omitempty" jsonschema:"all, recent_open_or_overdue, open, overdue, open_or_overdue, draft, refunded or last_N_months, such as last_3_months. Defaults to all."`
	UpdatedSince string `json:"updated_since,omitempty" jsonschema:"Only return credit notes updated since this RFC 3339 timestamp, e.g. 2026-12-01T09:00:00Z."`
	Sort         string `json:"sort,omitempty" jsonschema:"created_at or updated_at. Prefix with - for descending order."`
}

func registerListCreditNotes(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_credit_notes"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent credit notes, optionally filtered by view or last update time.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		if input.UpdatedSince != "" {
			if _, err := time.Parse(time.RFC3339, input.UpdatedSince); err != nil {
				return nil, nil, fmt.Errorf("updated_since must be a valid RFC 3339 timestamp: %w", err)
			}
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := facreditnotes.List(ctx, client, facreditnotes.ListOptions{
			View:         input.View,
			UpdatedSince: input.UpdatedSince,
			Sort:         input.Sort,
		})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"credit_notes": result}, nil
	})
}
