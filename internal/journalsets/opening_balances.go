package journalsets

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fajournalsets "github.com/ohheyrj/go-freeagent/journalsets"
)

// registerGetJournalSetOpeningBalances adds the read-only get_journal_set_opening_balances tool.
func registerGetJournalSetOpeningBalances(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_journal_set_opening_balances"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the FreeAgent journal set that records the company's opening balances.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fajournalsets.GetOpeningBalances(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"journal_set": result}, nil
	})
}
