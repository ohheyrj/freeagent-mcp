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

// registerDuplicateEstimate adds duplicate_estimate.
func registerDuplicateEstimate(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "duplicate_estimate"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Copy a FreeAgent estimate immediately. The copy is a draft dated today with the next reference. Check FreeAgent before retrying.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input estimateIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("estimate_id", input.EstimateID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		estimate, err := faestimates.Duplicate(ctx, client, input.EstimateID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"estimate": estimate}, nil
	})
}
