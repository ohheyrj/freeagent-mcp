// Package cashflow provides an MCP tool for historical FreeAgent cashflow.
package cashflow

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/dates"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facashflow "github.com/ohheyrj/go-freeagent/cashflow"
)

// Register adds the read-only cashflow tool to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetCashflow(server, client, mu)
}

// getCashflowInput selects an inclusive date range.
type getCashflowInput struct {
	FromDate string `json:"from_date" jsonschema:"Start date in YYYY-MM-DD format."`
	ToDate   string `json:"to_date" jsonschema:"End date in YYYY-MM-DD format, on or after from_date."`
}

// registerGetCashflow adds get_cashflow, which returns the summary under cashflow.
func registerGetCashflow(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_cashflow"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get historical FreeAgent cashflow for a date range: incoming and outgoing totals with monthly breakdowns, and the balance (incoming minus outgoing). This is not a forecast; future periods have zero totals. Requires Banking access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getCashflowInput) (*mcp.CallToolResult, any, error) {
		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := facashflow.Get(ctx, client, input.FromDate, input.ToDate)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"cashflow": result}, nil
	})
}
