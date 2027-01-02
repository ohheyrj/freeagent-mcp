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

// registerStartTimer adds start_timeslip_timer.
func registerStartTimer(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "start_timeslip_timer"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Start a timer on an existing FreeAgent timeslip. Takes effect immediately. Use create_timeslip first if there is no timeslip.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getTimeslipInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("timeslip_id", input.TimeslipID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		timeslip, err := fatimeslips.StartTimer(ctx, client, input.TimeslipID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"timeslip": timeslip}, nil
	})
}
