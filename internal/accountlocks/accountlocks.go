// Package accountlocks provides an MCP tool for reading FreeAgent account locks.
package accountlocks

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faaccountlocks "github.com/ohheyrj/go-freeagent/accountlocks"
)

// Register adds the read-only account lock tool to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListAccountLocks(server, client, mu)
}

// registerListAccountLocks adds list_account_locks, which returns the locks and permitted user lock dates.
func registerListAccountLocks(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_account_locks"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent account locks, which prevent changes to records dated on or before locked_to_date. Also returns the earliest and latest dates permitted for a user lock; if earliest_lock_date is absent, a user lock cannot be set. Requires Full Access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := faaccountlocks.List(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, result, nil
	})
}
