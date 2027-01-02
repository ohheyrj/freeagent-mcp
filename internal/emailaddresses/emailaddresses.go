// Package emailaddresses provides an MCP tool for listing verified FreeAgent sender addresses.
package emailaddresses

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faemailaddresses "github.com/ohheyrj/go-freeagent/emailaddresses"
)

// Register adds the read-only sender address tool to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListEmailAddresses(server, client, mu)
}

// registerListEmailAddresses adds list_email_addresses, which returns strings under email_addresses.
func registerListEmailAddresses(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_email_addresses"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List the verified sender email addresses that FreeAgent can send emails from, including any display names. These are not contact email addresses. An empty list means there are no verified senders.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := faemailaddresses.List(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"email_addresses": result}, nil
	})
}
