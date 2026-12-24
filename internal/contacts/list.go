package contacts

import (
	"context"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facontacts "github.com/ohheyrj/go-freeagent/contacts"
	"log/slog"
	"sync"
)

type listContactsInput struct {
	View string `json:"view,omitempty" jsonschema:"Filter contacts by all, active, clients, suppliers, active_projects, completed_projects, open_clients, open_suppliers, or hidden. Defaults to active."`
}

func registerListContacts(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_contacts"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List contacts.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listContactsInput) (*mcp.CallToolResult, any, error) {
		opts := facontacts.ListOptions{
			View: input.View,
		}
		mu.Lock()
		defer mu.Unlock()

		result, err := facontacts.List(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"contacts": result}, nil
	})
}
