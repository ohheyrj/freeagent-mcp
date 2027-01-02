package bank

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"freeagent-mcp/internal/ids"
	"freeagent-mcp/internal/inputs"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabank "github.com/ohheyrj/go-freeagent/bank"
)

type uploadBankStatementInput struct {
	AccountID    string              `json:"account_id" jsonschema:"FreeAgent account ID returned by list_bank_accounts."`
	Transactions []statementRowInput `json:"transactions" jsonschema:"At least one statement row. Include every row for each day covered."`
}

// statementRowInput requires an amount because FreeAgent would import an omitted one as zero.
type statementRowInput struct {
	DatedOn         string `json:"dated_on" jsonschema:"Transaction date in YYYY-MM-DD format."`
	Amount          string `json:"amount" jsonschema:"Signed decimal string in the company's native currency. Use a negative amount for money out."`
	Description     string `json:"description,omitempty"`
	FITID           string `json:"fitid,omitempty" jsonschema:"The bank's unique transaction identifier, not a FreeAgent ID."`
	TransactionType string `json:"transaction_type,omitempty" jsonschema:"CREDIT, DEBIT, INT (interest), DIV (dividend), FEE, SRVCHG (service charge), DEP (deposit), ATM, POS (point of sale), XFER (transfer), CHECK (cheque), PAYMENT, CASH, DIRECTDEP (direct deposit), DIRECTDEBIT, REPEATPMT (recurring payment) or OTHER. FreeAgent may override the amount's sign based on this type. Omit it to keep the signed amount."`
}

// registerUploadBankStatement adds upload_bank_statement. FreeAgent imports the
// rows after accepting them, so the result confirms only the upload.
func registerUploadBankStatement(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "upload_bank_statement"
	mcp.AddTool(server, &mcp.Tool{
		Name: toolName,
		Description: "Upload statement transactions to a FreeAgent bank account. This takes effect immediately without confirmation. " +
			"Send all rows for each day together in one call because FreeAgent deduplicates by date, amount and description. " +
			"Success confirms the upload only, so verify the imported transactions with list_bank_transactions.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input uploadBankStatementInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("account_id", input.AccountID); err != nil {
			return nil, nil, err
		}
		rows := make([]fabank.StatementTransaction, len(input.Transactions))
		for i, row := range input.Transactions {
			amount, err := inputs.OptionalDecimal("amount", &row.Amount)
			if err != nil {
				return nil, nil, fmt.Errorf("statement transaction %d: %w", i+1, err)
			}
			rows[i] = fabank.StatementTransaction{
				DatedOn:         row.DatedOn,
				Description:     row.Description,
				Amount:          *amount,
				FITID:           row.FITID,
				TransactionType: fabank.TransactionType(strings.ToUpper(row.TransactionType)),
			}
		}

		mu.Lock()
		defer mu.Unlock()

		if err := fabank.UploadStatement(ctx, client, input.AccountID, rows); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"uploaded": true, "account_id": input.AccountID, "transaction_count": len(rows)}, nil
	})
}
