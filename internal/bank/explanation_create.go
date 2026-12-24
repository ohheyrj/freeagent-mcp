package bank

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"sync"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabank "github.com/ohheyrj/go-freeagent/bank"
)

type createBankTransactionExplanationInput struct {
	TransactionID string `json:"transaction_id" jsonschema:"Numeric ID from the end of the bank transaction URL."`
	CategoryCode  string `json:"category_code" jsonschema:"Nominal code returned by list_categories."`
	Description   string `json:"description" jsonschema:"Description to save on the explanation."`
}

func registerCreateBankTransactionExplanationTool(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_bank_transaction_explanation"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Create bank transaction explanation in FreeAgent.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createBankTransactionExplanationInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("transaction_id", input.TransactionID); err != nil {
			return nil, nil, err
		}
		if strings.TrimSpace(input.CategoryCode) == "" {
			return nil, nil, fmt.Errorf("category_code must not be blank")
		}
		if strings.TrimSpace(input.Description) == "" {
			return nil, nil, fmt.Errorf("description must not be blank")
		}
		mu.Lock()
		defer mu.Unlock()

		categoryURL, err := categories.ResolveURL(ctx, client, strings.TrimSpace(input.CategoryCode))
		if err != nil {
			return nil, nil, err
		}

		transaction, err := getExplainableTransaction(ctx, client, input.TransactionID)
		if err != nil {
			return nil, nil, err
		}

		opts := fabank.CreateTransactionExplanationOptions{
			BankTransactionURL: client.ResourceURL("/bank_transactions/" + input.TransactionID),
			CategoryURL:        categoryURL,
			DatedOn:            transaction.DatedOn,
			GrossValue:         transaction.Amount,
			Description:        input.Description,
		}

		explanation, err := fabank.CreateTransactionExplanation(ctx, client, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"explanation": explanation}, nil
	})
}

func getExplainableTransaction(ctx context.Context, client *freeagent.Client, id string) (fabank.Transaction, error) {
	transaction, err := fabank.GetTransaction(ctx, client, id)
	if err != nil {
		return fabank.Transaction{}, fmt.Errorf("get bank transaction: %w", err)
	}

	amount, ok := new(big.Rat).SetString(transaction.Amount)
	if !ok || amount.Sign() >= 0 {
		return fabank.Transaction{}, fmt.Errorf("transaction %s is not an outgoing payment", id)
	}

	unexplained, ok := new(big.Rat).SetString(transaction.UnexplainedAmount)
	if !ok || unexplained.Cmp(amount) != 0 {
		return fabank.Transaction{}, fmt.Errorf("transaction %s is not fully unexplained", id)
	}

	return transaction, nil
}
