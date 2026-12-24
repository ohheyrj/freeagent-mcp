package bank

import (
	"context"
	"log/slog"
	"net/url"
	"path"
	"sync"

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
			summaries = append(summaries, bankAccountSummary{
				ID:             path.Base(parsedURL.Path),
				Name:           account.Name,
				Currency:       account.Currency,
				BankName:       account.BankName,
				CurrentBalance: account.CurrentBalance,
				Type:           account.Type,
				Status:         account.Status,
			})
		}
		slog.Info("MCP tool call finished", "tool", "list_bank_accounts", "outcome", "success")

		return nil, map[string]any{"accounts": summaries}, nil
	})
}
