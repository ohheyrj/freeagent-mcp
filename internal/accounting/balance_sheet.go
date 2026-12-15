package accounting

import (
	"context"
	"freeagent-mcp/internal/dates"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type getBalanceSheetInput struct {
	AsAtDate string `json:"as_at_date,omitempty" jsonschema:"Balance sheet date in YYYY-MM-DD format. Omit to use FreeAgent's default."`
}

func registerGetBalanceSheet(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_balance_sheet"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get company balance sheet. Optional as_at_date parameter can be used to specify the date of the balance sheet.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(_ context.Context, _ *mcp.CallToolRequest, input getBalanceSheetInput) (*mcp.CallToolResult, any, error) {
		if input.AsAtDate != "" {
			if err := dates.Validate("as_at_date", input.AsAtDate); err != nil {
				return nil, nil, err
			}
		}

		opts := freeagent.GetBalanceSheetInput {
			AsAtDate: input.AsAtDate,
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := client.GetBalanceSheet(opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"balance_sheet": result}, nil
	})
}
