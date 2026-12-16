package company

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
	"log/slog"
	"sync"
)

func registerListBusinessCategories(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_business_categories"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List the business categories available for classifying a company in FreeAgent. These are not accounting categories.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := client.ListBusinessCategories()
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"business_categories": result}, nil
	})
}
