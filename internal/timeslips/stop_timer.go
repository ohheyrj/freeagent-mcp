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

// registerStopTimer adds stop_timeslip_timer.
func registerStopTimer(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "stop_timeslip_timer"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Stop the running timer on a FreeAgent timeslip and keep the timeslip. Takes effect immediately.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getTimeslipInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("timeslip_id", input.TimeslipID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		timeslip, err := fatimeslips.StopTimer(ctx, client, input.TimeslipID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"timeslip": timeslip}, nil
	})
}
