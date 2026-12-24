package timeslips

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/dates"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatimeslips "github.com/ohheyrj/go-freeagent/timeslips"
)

type listTimeslipInput struct {
	FromDate  string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format."`
	ToDate    string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format."`
	ProjectID string `json:"project_id,omitempty"`
}

func registerTimeslipTools(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_timeslips",
		Description: "List timeslips in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listTimeslipInput) (*mcp.CallToolResult, any, error) {

		opts := fatimeslips.ListOptions{
			FromDate:  input.FromDate,
			ToDate:    input.ToDate,
			ProjectID: input.ProjectID,
		}

		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()
		timeslips, err := fatimeslips.List(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_timeslips", "outcome", "success")

		return nil, map[string]any{"timeslips": timeslips}, nil
	})
}
