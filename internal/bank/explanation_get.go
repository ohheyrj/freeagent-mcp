package bank

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabank "github.com/ohheyrj/go-freeagent/bank"
)

type getBankTransactionExplanationInput struct {
	ExplanationID string `json:"explanation_id" jsonschema:"Numeric ID from the end of the explanation URL. For example, use 42 for /bank_transaction_explanations/42."`
}

func registerGetBankTransactionExplanation(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_bank_transaction_explanation"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a bank transaction explanation by its explanation ID, not the bank transaction ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getBankTransactionExplanationInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("explanation_id", input.ExplanationID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fabank.GetTransactionExplanation(ctx, client, input.ExplanationID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"bank_transaction_explanation": result}, nil
	})
}
