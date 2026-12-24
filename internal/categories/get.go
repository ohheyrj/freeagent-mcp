package categories

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facategories "github.com/ohheyrj/go-freeagent/categories"
)

// getCategoryInput identifies a category by its nominal code.
type getCategoryInput struct {
	NominalCode string `json:"nominal_code" jsonschema:"Nominal code returned by list_categories. For example, 285 or 285-1."`
}

// registerGetCategory adds the read-only get_category tool to server.
func registerGetCategory(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_category"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent category by nominal code.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getCategoryInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := facategories.Get(ctx, client, input.NominalCode)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"category": result}, nil
	})
}
