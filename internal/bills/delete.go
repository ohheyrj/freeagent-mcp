package bills

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabills "github.com/ohheyrj/go-freeagent/bills"
)

// registerDeleteBill registers a tool that deletes a supplier bill immediately without confirmation.
func registerDeleteBill(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "delete_bill"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Delete a supplier bill from FreeAgent by its numeric ID. The tool deletes the bill immediately without asking for confirmation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input billIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("bill_id", input.BillID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		err := fabills.Delete(ctx, client, input.BillID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"deleted": true, "bill_id": input.BillID}, nil
	})
}
