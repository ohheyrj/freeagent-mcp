package bank

import (
	"context"
	"log/slog"
	"net/url"
	"path"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabank "github.com/ohheyrj/go-freeagent/bank"
)

type bankAccountSummary struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Currency       string `json:"currency"`
	BankName       string `json:"bank_name,omitempty"`
	CurrentBalance string `json:"current_balance,omitempty"`
	Type           string `json:"type,omitempty"`
	Status         string `json:"status,omitempty"`
}

// getBankAccountInput identifies a bank account by its numeric ID.
type getBankAccountInput struct {
	AccountID string `json:"account_id" jsonschema:"Numeric FreeAgent ID from list_bank_accounts, not the bank account number."`
}

func registerBankAccountTools(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_bank_accounts",
		Description: "List bank accounts in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		accounts, err := fabank.ListAccounts(ctx, client, "")
		if err != nil {
			return nil, nil, err
		}
		summaries := make([]bankAccountSummary, 0, len(accounts))

		for _, account := range accounts {
			parsedURL, err := url.Parse(account.URL)
			if err != nil {
				return nil, nil, err
			}
			summaries = append(summaries, summarizeAccount(account, path.Base(parsedURL.Path)))
		}
		slog.Info("MCP tool call finished", "tool", "list_bank_accounts", "outcome", "success")

		return nil, map[string]any{"accounts": summaries}, nil
	})
}

// registerGetBankAccount adds the read-only get_bank_account tool to server.
func registerGetBankAccount(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_bank_account"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent bank account summary by ID, excluding banking identifiers.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getBankAccountInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("account_id", input.AccountID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fabank.Get(ctx, client, input.AccountID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"bank_account": summarizeAccount(result, input.AccountID)}, nil
	})
}

// Keep account numbers and routing details out of both read-only tools.
func summarizeAccount(account fabank.Account, id string) bankAccountSummary {
	return bankAccountSummary{
		ID:             id,
		Name:           account.Name,
		Currency:       account.Currency,
		BankName:       account.BankName,
		CurrentBalance: account.CurrentBalance,
		Type:           account.Type,
		Status:         account.Status,
	}
}
