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

// getTimeslipInput identifies a timeslip by its numeric ID.
type getTimeslipInput struct {
	TimeslipID string `json:"timeslip_id" jsonschema:"Numeric timeslip ID returned by list_timeslips."`
}

// registerGetTimeslip adds the read-only get_timeslip tool to server.
func registerGetTimeslip(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_timeslip"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent timeslip by ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getTimeslipInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("timeslip_id", input.TimeslipID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()

		result, err := fatimeslips.Get(ctx, client, input.TimeslipID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"timeslip": result}, nil
	})
}
