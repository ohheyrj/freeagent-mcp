// Package transactions provides MCP tools for reading FreeAgent accounting transactions.
// The bank package covers bank account transactions.
package transactions

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/dates"
	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatransactions "github.com/ohheyrj/go-freeagent/transactions"
)

// Register adds the read-only accounting transaction tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListAccountingTransactions(server, client, mu)
	registerGetAccountingTransaction(server, client, mu)
}

// listAccountingTransactionsInput filters accounting entries by date and nominal code.
type listAccountingTransactionsInput struct {
	FromDate    string `json:"from_date,omitempty" jsonschema:"Start date in YYYY-MM-DD format. Omit both dates for the current accounting period to today. The range is limited to 12 months or a single accounting year."`
	ToDate      string `json:"to_date,omitempty" jsonschema:"End date in YYYY-MM-DD format, on or after from_date."`
	NominalCode string `json:"nominal_code,omitempty" jsonschema:"Only return entries for this category nominal code, including any subaccount suffix, e.g. 750-1."`
}

// registerListAccountingTransactions adds list_accounting_transactions, which
// returns all matching pages under accounting_transactions.
func registerListAccountingTransactions(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_accounting_transactions"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent accounting transactions: the ledger entries posted to accounting categories. These are not bank transactions; use the bank transaction tools for bank account activity. debit_value is negative for credits. Requires Tax, Accounting & Users access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listAccountingTransactionsInput) (*mcp.CallToolResult, any, error) {
		if err := dates.ValidateRange(input.FromDate, input.ToDate); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fatransactions.List(ctx, client, fatransactions.ListOptions{
			FromDate:    input.FromDate,
			ToDate:      input.ToDate,
			NominalCode: input.NominalCode,
		})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"accounting_transactions": result}, nil
	})
}

// getAccountingTransactionInput identifies an accounting entry by its own ID, not its source item's ID.
type getAccountingTransactionInput struct {
	TransactionID string `json:"accounting_transaction_id" jsonschema:"Numeric ID from the URL returned by list_accounting_transactions, not a bank transaction or source item ID. For example, use 42 for /accounting/transactions/42."`
}

// registerGetAccountingTransaction adds get_accounting_transaction, which
// returns one entry under accounting_transaction.
func registerGetAccountingTransaction(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_accounting_transaction"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get one FreeAgent accounting transaction (a ledger entry, not a bank transaction) by ID. debit_value is negative for credits. Requires Tax, Accounting & Users access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getAccountingTransactionInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("accounting_transaction_id", input.TransactionID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fatransactions.Get(ctx, client, input.TransactionID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"accounting_transaction": result}, nil
	})
}
