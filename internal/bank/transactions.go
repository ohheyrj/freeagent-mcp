package bank

import (
	"context"
	"fmt"
	"freeagent-mcp/internal/dates"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
	"log/slog"
	"sync"
)

type listBanktransactionsInput struct {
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
	}, func(_ context.Context, _ *mcp.CallToolRequest, input listBanktransactionsInput) (*mcp.CallToolResult, any, error) {

		opts := freeagent.ListBankTransactionsOptions{
			AccountID: input.AccountID,
			ToDate:    input.ToDate,
			FromDate:  input.FromDate,
			View:      input.View,
		}

		if input.AccountID == "" {
			return nil, nil, fmt.Errorf("account_id must be provided")
		}

		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()
		transactions, err := client.ListBankTransactions(opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_bank_transactions", "outcome", "success")

		return nil, map[string]any{"transactions": transactions}, nil
	})
}
