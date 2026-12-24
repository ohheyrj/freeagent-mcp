package users

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fausers "github.com/ohheyrj/go-freeagent/users"
)

// getUserInput identifies a user by its numeric ID.
type getUserInput struct {
	UserID string `json:"user_id" jsonschema:"Numeric user ID returned by list_users."`
}

// registerGetUser adds the read-only get_user tool to server.
func registerGetUser(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_user"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent user by ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getUserInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("user_id", input.UserID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()

		result, err := fausers.Get(ctx, client, input.UserID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"user": result}, nil
	})
}
