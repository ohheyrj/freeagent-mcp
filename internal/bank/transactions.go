package bank

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/dates"
	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabank "github.com/ohheyrj/go-freeagent/bank"
)

type listBankTransactionsInput struct {
	AccountID string `json:"account_id" jsonschema:"FreeAgent account ID returned by list_bank_accounts."`
	FromDate  string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format."`
	ToDate    string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format."`
	View      string `json:"view,omitempty" jsonschema:"Can be all, unexplained, explained, manual, imported, or marked_for_review"`
}

func registerBankTransactionTools(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_bank_transactions",
		Description: "List bank transactions in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listBankTransactionsInput) (*mcp.CallToolResult, any, error) {

		opts := fabank.ListTransactionsOptions{
			AccountID: input.AccountID,
			ToDate:    input.ToDate,
			FromDate:  input.FromDate,
			View:      input.View,
		}

		if err := ids.ValidatePositive("account_id", input.AccountID); err != nil {
			return nil, nil, err
		}

		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()
		transactions, err := fabank.ListTransactions(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_bank_transactions", "outcome", "success")

		return nil, map[string]any{"transactions": transactions}, nil
	})
}
