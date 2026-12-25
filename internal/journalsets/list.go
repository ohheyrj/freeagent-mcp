package journalsets

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fajournalsets "github.com/ohheyrj/go-freeagent/journalsets"
)

// listInput filters journal sets. Omit all fields to list every journal set.
type listInput struct {
	FromDate     string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format."`
	ToDate       string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format."`
	UpdatedSince string `json:"updated_since,omitempty" jsonschema:"Only return journal sets updated since this RFC 3339 timestamp, e.g. 2026-12-01T09:00:00Z."`
	Tag          string `json:"tag,omitempty" jsonschema:"Filter journal sets by tag."`
}

// registerListJournalSets adds the read-only list_journal_sets tool to server.
// It returns all matching pages under the journal_sets key.
func registerListJournalSets(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_journal_sets"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent journal sets, optionally filtered by date range, last update time or tag.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listInput) (*mcp.CallToolResult, any, error) {
		if input.UpdatedSince != "" {
			if _, err := time.Parse(time.RFC3339, input.UpdatedSince); err != nil {
				return nil, nil, fmt.Errorf("updated_since must be a valid RFC 3339 timestamp: %w", err)
			}
		}

		opts := fajournalsets.ListOptions{
			FromDate:     input.FromDate,
			ToDate:       input.ToDate,
			UpdatedSince: input.UpdatedSince,
			Tag:          input.Tag,
		}

		mu.Lock()
		defer mu.Unlock()
		result, err := fajournalsets.List(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"journal_sets": result}, nil
	})
}
