package bank

import (
	"context"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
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
	}, func(_ context.Context, _ *mcp.CallToolRequest, input createBankTransactionExplanationInput) (*mcp.CallToolResult, any, error) {
		if id, err := strconv.ParseUint(input.TransactionID, 10, 64); err != nil || id == 0 {
			return nil, nil, fmt.Errorf("transaction_id must be a positive numeric ID")
		}
		if strings.TrimSpace(input.CategoryCode) == "" {
			return nil, nil, fmt.Errorf("category_code must not be blank")
		}
		if strings.TrimSpace(input.Description) == "" {
			return nil, nil, fmt.Errorf("description must not be blank")
		}
		mu.Lock()
		defer mu.Unlock()

		categoryURL, err := resolveCategoryURL(client, strings.TrimSpace(input.CategoryCode))
		if err != nil {
			return nil, nil, err
		}

		transaction, err := getExplainableTransaction(client, input.TransactionID)
		if err != nil {
			return nil, nil, err
		}

		opts := freeagent.CreateBankTransactionExplanationOptions{
			BankTransactionURL: strings.TrimRight(freeagent.BaseURL, "/") + "/bank_transactions/" + input.TransactionID,
			CategoryURL:        categoryURL,
			DatedOn:            transaction.DatedOn,
			GrossValue:         transaction.Amount,
			Description:        input.Description,
		}

		explanation, err := client.CreateBankTransactionExplanation(opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"explanation": explanation}, nil
	})
}

func resolveCategoryURL(client *freeagent.Client, code string) (string, error) {
	categories, err := client.ListCategories(freeagent.ListCategoriesOptions{})
	if err != nil {
		return "", fmt.Errorf("list categories: %w", err)
	}

	var categoryURL string
	for _, group := range [][]freeagent.Category{
		categories.AdminExpenses, categories.CostOfSales, categories.Income, categories.General,
	} {
		for _, category := range group {
			if category.NominalCode == code && category.URL != "" {
				categoryURL = category.URL
				break
			}
		}
		if categoryURL != "" {
			break
		}
	}
	if categoryURL == "" {
		return "", fmt.Errorf("no category URL found for nominal code %q", code)
	}
	return categoryURL, nil
}

func getExplainableTransaction(client *freeagent.Client, id string) (freeagent.BankTransaction, error) {
	transaction, err := client.GetBankTransaction(id)
	if err != nil {
		return freeagent.BankTransaction{}, fmt.Errorf("get bank transaction: %w", err)
	}

	amount, ok := new(big.Rat).SetString(transaction.Amount)
	if !ok || amount.Sign() >= 0 {
		return freeagent.BankTransaction{}, fmt.Errorf("transaction %s is not an outgoing payment", id)
	}

	unexplained, ok := new(big.Rat).SetString(transaction.UnexplainedAmount)
	if !ok || unexplained.Cmp(amount) != 0 {
		return freeagent.BankTransaction{}, fmt.Errorf("transaction %s is not fully unexplained", id)
	}

	return transaction, nil
}
