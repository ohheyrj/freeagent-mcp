package creditnotereconciliations

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fareconciliations "github.com/ohheyrj/go-freeagent/creditnotereconciliations"
)

type getInput struct {
	ReconciliationID string `json:"credit_note_reconciliation_id" jsonschema:"Numeric ID from the end of the URL returned by list_credit_note_reconciliations. Not the invoice or credit note ID."`
}

func registerGetReconciliation(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_credit_note_reconciliation"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent credit note reconciliation.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("credit_note_reconciliation_id", input.ReconciliationID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := fareconciliations.Get(ctx, client, input.ReconciliationID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"credit_note_reconciliation": result}, nil
	})
}
