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

type getInput struct {
	CreditNoteID string `json:"credit_note_id" jsonschema:"Numeric ID from the end of the credit note URL returned by list_credit_notes. Not the credit note reference."`
}

func registerGetCreditNote(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_credit_note"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent credit note, including its line items.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("credit_note_id", input.CreditNoteID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := facreditnotes.Get(ctx, client, input.CreditNoteID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"credit_note": result}, nil
	})
}
