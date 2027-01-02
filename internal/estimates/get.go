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

type estimateIDInput struct {
	EstimateID string `json:"estimate_id" jsonschema:"Numeric ID from the end of the estimate URL returned by list_estimates. Not the estimate reference."`
}

// registerGetEstimate adds the read-only get_estimate tool.
func registerGetEstimate(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_estimate"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent estimate and its line items by numeric ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input estimateIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("estimate_id", input.EstimateID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := faestimates.Get(ctx, client, input.EstimateID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"estimate": result}, nil
	})
}
