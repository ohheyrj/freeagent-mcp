package vatreturns

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
	"log/slog"
	"sync"
)

func registerListVATReturns(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_vat_returns"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List VAT returns.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := client.ListVATReturns()
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"vat_returns": result}, nil
	})
}
