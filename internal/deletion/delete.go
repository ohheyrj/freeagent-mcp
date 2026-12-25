// Package deletion registers opt-in MCP tools that delete one resource by numeric ID.
package deletion

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/ids"
)

// ByID reuses a resource's typed lookup input for deletion. The caller must
// check the tool's own permission before registering it.
func ByID[Input any](server *mcp.Server, client *freeagent.Client, mu *sync.Mutex,
	name, description, field string, idOf func(Input) string,
	remove func(context.Context, *freeagent.Client, string) error,
) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        name,
		Description: description + " This takes effect immediately without confirmation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input Input) (*mcp.CallToolResult, any, error) {
		id := idOf(input)
		if err := ids.ValidatePositive(field, id); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if err := remove(ctx, client, id); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", name, "outcome", "success")
		return nil, map[string]any{"deleted": true, field: id}, nil
	})
}
