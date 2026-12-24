package accounting

import (
	"context"
	"freeagent-mcp/internal/dates"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faaccounting "github.com/ohheyrj/go-freeagent/accounting"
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
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getBalanceSheetInput) (*mcp.CallToolResult, any, error) {
		if input.AsAtDate != "" {
			if err := dates.Validate("as_at_date", input.AsAtDate); err != nil {
				return nil, nil, err
			}
		}

		opts := faaccounting.BalanceSheetOptions{
			AsAtDate: input.AsAtDate,
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := faaccounting.GetBalanceSheet(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"balance_sheet": result}, nil
	})
}

// registerGetBalanceSheetOpeningBalances adds the read-only get_balance_sheet_opening_balances tool to server.
func registerGetBalanceSheetOpeningBalances(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_balance_sheet_opening_balances"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the company's opening balance sheet in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := faaccounting.GetBalanceSheetOpeningBalances(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"balance_sheet": result}, nil
	})
}
