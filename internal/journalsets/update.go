package journalsets

import (
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fajournalsets "github.com/ohheyrj/go-freeagent/journalsets"

	"freeagent-mcp/internal/ids"
)

// updateJournalSetInput preserves omitted fields and lets callers explicitly clear a tag.
type updateJournalSetInput struct {
	journalSetIDInput
	DatedOn        *string       `json:"dated_on,omitempty" jsonschema:"New journal date in YYYY-MM-DD format."`
	Description    *string       `json:"description,omitempty" jsonschema:"New nonblank description."`
	Tag            *string       `json:"tag,omitempty" jsonschema:"Tagged sets cannot be edited in the FreeAgent web app. Pass an empty string to clear the tag."`
	JournalEntries []entryChange `json:"journal_entries,omitempty" jsonschema:"Individual additions, edits or deletions, not a replacement list. The final set must balance."`
}

// registerUpdateJournalSet adds update_journal_set. FreeAgent checks the balance
// including unchanged entries, so the submitted changes need not balance alone.
func registerUpdateJournalSet(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_journal_set"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update a FreeAgent journal set immediately. Omitted fields and entries stay unchanged. To remove a line, supply only journal_entry_id and delete: true on that line.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateJournalSetInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("journal_set_id", input.JournalSetID); err != nil {
			return nil, nil, err
		}
		opts := fajournalsets.UpdateOptions{DatedOn: input.DatedOn, Description: input.Description, Tag: input.Tag}
		for i, change := range input.JournalEntries {
			entry, err := change.options(client, input.JournalSetID)
			if err != nil {
				return nil, nil, fmt.Errorf("journal entry %d: %w", i+1, err)
			}
			opts.JournalEntries = append(opts.JournalEntries, entry)
		}
		mu.Lock()
		defer mu.Unlock()
		if err := fajournalsets.Update(ctx, client, input.JournalSetID, opts); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "journal_set_id": input.JournalSetID}, nil
	})
}
