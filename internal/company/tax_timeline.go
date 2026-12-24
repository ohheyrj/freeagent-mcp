package company

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facompany "github.com/ohheyrj/go-freeagent/company"
	"log/slog"
	"sync"
)

func registerGetTaxTimeline(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_tax_timeline"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get upcoming tax deadlines, filings and payments, including amounts due and personal tax obligations where available.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := facompany.GetTaxTimeline(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"timeline_items": result}, nil
	})
}
