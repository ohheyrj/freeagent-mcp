package journalsets

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fajournalsets "github.com/ohheyrj/go-freeagent/journalsets"

	"freeagent-mcp/internal/ids"
)

// journalSetIDInput identifies a journal set by its numeric resource ID.
type journalSetIDInput struct {
	JournalSetID string `json:"journal_set_id" jsonschema:"Numeric ID at the end of the journal set URL returned by list_journal_sets. For /journal_sets/42, use 42."`
}

// registerGetJournalSet adds the read-only get_journal_set tool to server.
func registerGetJournalSet(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_journal_set"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent journal set by its numeric ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input journalSetIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("journal_set_id", input.JournalSetID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fajournalsets.Get(ctx, client, input.JournalSetID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"journal_set": result}, nil
	})
}
