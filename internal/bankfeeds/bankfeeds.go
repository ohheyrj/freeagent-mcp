// Package bankfeeds provides MCP tools for reading FreeAgent bank feeds.
package bankfeeds

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabankfeeds "github.com/ohheyrj/go-freeagent/bankfeeds"
)

// Register adds the read-only bank feed tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListBankFeeds(server, client, mu)
	registerGetBankFeed(server, client, mu)
}

// registerListBankFeeds adds list_bank_feeds, which returns all pages under bank_feeds.
func registerListBankFeeds(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_bank_feeds"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent bank feeds with their linked bank account, connection state and, where available, Strong Customer Authentication expiry. Requires Banking access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fabankfeeds.List(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"bank_feeds": result}, nil
	})
}

// getBankFeedInput identifies a feed by its own ID, not its bank account ID.
type getBankFeedInput struct {
	BankFeedID string `json:"bank_feed_id" jsonschema:"Numeric ID from the bank feed URL returned by list_bank_feeds, not the bank account ID. For example, use 42 for /bank_feeds/42."`
}

// registerGetBankFeed adds get_bank_feed, which returns one feed under bank_feed.
func registerGetBankFeed(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_bank_feed"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent bank feed and its connection state by bank feed ID. Requires Banking access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getBankFeedInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("bank_feed_id", input.BankFeedID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fabankfeeds.Get(ctx, client, input.BankFeedID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"bank_feed": result}, nil
	})
}
