package timeslips

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatimeslips "github.com/ohheyrj/go-freeagent/timeslips"
)

type deleteTimeslipInput struct {
	TimeslipID string `json:"timeslip_id" jsonschema:"Numeric FreeAgent ID of the timeslip to delete."`
}

// registerTimeslipDeleteTool adds the opt-in delete_timeslip tool.
func registerTimeslipDeleteTool(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "delete_timeslip",
		Description: "Delete a time entry in FreeAgent immediately without confirmation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input deleteTimeslipInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("timeslip_id", input.TimeslipID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		err := fatimeslips.Delete(ctx, client, input.TimeslipID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "delete_timeslip", "outcome", "success")
		return nil, map[string]any{"deleted": true, "timeslip_id": input.TimeslipID}, nil
	})
}
