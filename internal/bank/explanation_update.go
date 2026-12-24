package bank

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"

	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabank "github.com/ohheyrj/go-freeagent/bank"
)

type updateBankTransactionExplanationInput struct {
	CategoryCode  *string `json:"category_code,omitempty"`
	Description   *string `json:"description,omitempty"`
	ExplanationID string  `json:"explanation_id"`
}

func registerUpdateBankTransactionExplanation(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_bank_transaction_explanation"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Update the category or description of an existing bank transaction explanation. Only supplied fields are changed.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateBankTransactionExplanationInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("explanation_id", input.ExplanationID); err != nil {
			return nil, nil, err
		}
		if input.CategoryCode == nil && input.Description == nil {
			return nil, nil, errors.New("at least one of category_code or description is required")
		}

		opts := fabank.UpdateTransactionExplanationOptions{
			Description: input.Description,
		}

		mu.Lock()
		defer mu.Unlock()

		if input.CategoryCode != nil {
			categoryURL, err := categories.ResolveURL(ctx, client, strings.TrimSpace(*input.CategoryCode))
			if err != nil {
				return nil, nil, err
			}
			opts.CategoryURL = &categoryURL
		}

		err := fabank.UpdateTransactionExplanation(ctx, client, input.ExplanationID, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{
			"updated":        true,
			"explanation_id": input.ExplanationID,
		}, nil

	})
}
