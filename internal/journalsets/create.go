package journalsets

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fajournalsets "github.com/ohheyrj/go-freeagent/journalsets"
)

// createJournalSetInput describes a complete journal set, not an opening balance.
type createJournalSetInput struct {
	DatedOn        string          `json:"dated_on" jsonschema:"Journal date in YYYY-MM-DD format."`
	Description    string          `json:"description" jsonschema:"Description of the journal set."`
	Tag            string          `json:"tag,omitempty" jsonschema:"Tagged journal sets can only be edited via the API, not in the FreeAgent web app."`
	JournalEntries []newEntryInput `json:"journal_entries" jsonschema:"One or more entries whose signed debit values sum to zero."`
}

// registerCreateJournalSet adds create_journal_set. FreeAgent may return only the new set's URL.
func registerCreateJournalSet(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_journal_set"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create a balanced FreeAgent journal set immediately. Debit and credit values must sum to zero.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createJournalSetInput) (*mcp.CallToolResult, any, error) {
		opts := fajournalsets.CreateOptions{DatedOn: input.DatedOn, Description: input.Description, Tag: input.Tag}
		for i, line := range input.JournalEntries {
			change := entryChange{CategoryCode: &line.CategoryCode, DebitValue: &line.DebitValue, entryLinks: line.entryLinks}
			entry, err := change.options(client, "")
			if err != nil {
				return nil, nil, fmt.Errorf("journal entry %d: %w", i+1, err)
			}
			opts.JournalEntries = append(opts.JournalEntries, entry)
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := fajournalsets.Create(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"journal_set": result}, nil
	})
}
