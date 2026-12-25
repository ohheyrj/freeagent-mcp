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

// registerDeleteJournalSet adds the destructive delete_journal_set tool to server.
func registerDeleteJournalSet(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "delete_journal_set"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Delete a FreeAgent journal set by its numeric ID. Deletion is immediate and does not prompt for confirmation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input journalSetIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("journal_set_id", input.JournalSetID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		err := fajournalsets.Delete(ctx, client, input.JournalSetID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"deleted": true, "journal_set_id": input.JournalSetID}, nil
	})
}
