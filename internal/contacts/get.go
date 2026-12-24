package contacts

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facontacts "github.com/ohheyrj/go-freeagent/contacts"
)

type getContactInput struct {
	ContactID string `json:"contact_id" jsonschema:"Numeric ID from the end of the invoice's contact URL. For example, use 42 for /contacts/42."`
}

func registerGetContact(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_contact"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent contact.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getContactInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("contact_id", input.ContactID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := facontacts.Get(ctx, client, input.ContactID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"contact": result}, nil
	})
}
