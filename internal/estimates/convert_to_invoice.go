package estimates

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

// registerConvertEstimateToInvoice adds convert_estimate_to_invoice.
func registerConvertEstimateToInvoice(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "convert_estimate_to_invoice"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create an invoice from a FreeAgent estimate immediately and mark the estimate as invoiced. Returns the estimate, whose invoice field is the new invoice's URL. Does not control the new invoice's automatic email settings, so check them in FreeAgent before issuing it. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input estimateIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("estimate_id", input.EstimateID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		estimate, err := faestimates.ConvertToInvoice(ctx, client, input.EstimateID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"estimate": estimate}, nil
	})
}
