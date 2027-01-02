package creditnotes

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facreditnotes "github.com/ohheyrj/go-freeagent/creditnotes"
)

type setCreditNoteStatusInput struct {
	getInput
	Status string `json:"status" jsonschema:"mark_as_sent issues the credit note or reopens a cancelled one. mark_as_draft returns it to draft."`
}

// registerSetCreditNoteStatus adds set_credit_note_status. The SDK accepts only
// the sent and draft transitions.
func registerSetCreditNoteStatus(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "set_credit_note_status"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Mark a FreeAgent credit note as sent or draft immediately. Only records the status and does not email the credit note. FreeAgent's API has no cancel action for credit notes.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input setCreditNoteStatusInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("credit_note_id", input.CreditNoteID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if err := facreditnotes.SetStatus(ctx, client, input.CreditNoteID, facreditnotes.CreditNoteStatus(input.Status)); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "credit_note_id": input.CreditNoteID, "status": input.Status}, nil
	})
}
