package bills

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	fabills "github.com/ohheyrj/go-freeagent/bills"

	"freeagent-mcp/internal/ids"
)

// billIDInput identifies a bill for retrieval or deletion by resource ID, not supplier reference.
type billIDInput struct {
	BillID string `json:"bill_id" jsonschema:"Numeric ID at the end of the bill URL returned by list_bills, not the supplier's bill reference. For /bills/42, use 42."`
}

// registerGetBill registers a tool that retrieves a supplier bill by its numeric resource ID.
func registerGetBill(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_bill"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a supplier bill from FreeAgent by ID, including line items and attachment metadata when available.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input billIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("bill_id", input.BillID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fabills.Get(ctx, client, input.BillID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"bill": result}, nil
	})
}
