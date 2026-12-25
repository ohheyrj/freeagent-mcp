package accounting

import (
	"context"
	"errors"
	"freeagent-mcp/internal/dates"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faaccounting "github.com/ohheyrj/go-freeagent/accounting"
)

type getTrialBalanceSummaryInput struct {
	ToDate   string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format. Required when from_date is provided."`
	FromDate string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format. Must be on or before to_date."`
}

func registerGetTrialBalanceSummary(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_trial_balance_summary"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the company's trial balance summary. Omit both dates to use FreeAgent's defaults.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getTrialBalanceSummaryInput) (*mcp.CallToolResult, any, error) {
		if input.FromDate != "" && input.ToDate == "" {
			return nil, nil, errors.New("to_date is required when from_date is provided")
		}
		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}

		opts := faaccounting.TrialBalanceSummaryOptions{
			ToDate:   input.ToDate,
			FromDate: input.FromDate,
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := faaccounting.GetTrialBalanceSummary(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"trial_balance_summary": result}, nil
	})
}

// registerGetTrialBalanceOpeningBalances adds the read-only get_trial_balance_opening_balances tool to server.
func registerGetTrialBalanceOpeningBalances(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_trial_balance_opening_balances"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the company's opening trial balance in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := faaccounting.GetTrialBalanceOpeningBalances(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"trial_balance_summary": result}, nil
	})
}
