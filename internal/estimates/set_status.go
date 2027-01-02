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

type setEstimateStatusInput struct {
	estimateIDInput
	Status string `json:"status" jsonschema:"draft, sent, approved or rejected. Use convert_estimate_to_invoice to invoice an estimate."`
}

// registerSetEstimateStatus adds set_estimate_status. It records a status and never emails.
func registerSetEstimateStatus(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "set_estimate_status"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Mark a FreeAgent estimate as draft, sent, approved or rejected immediately. Marking it as sent only records the status and does not email the customer.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input setEstimateStatusInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("estimate_id", input.EstimateID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if err := faestimates.SetStatus(ctx, client, input.EstimateID, faestimates.Status("mark_as_"+input.Status)); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"updated": true, "estimate_id": input.EstimateID}, nil
	})
}
