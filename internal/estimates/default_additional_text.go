package estimates

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

// registerGetEstimateDefaultAdditionalText adds the read-only get_estimate_default_additional_text tool.
func registerGetEstimateDefaultAdditionalText(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_estimate_default_additional_text"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the additional text shown on all of the company's FreeAgent estimates. Empty when unset.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		result, err := faestimates.GetDefaultAdditionalText(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"default_additional_text": result}, nil
	})
}
