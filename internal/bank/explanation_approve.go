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

type approveBankTransactionExplanationInput struct {
	ExplanationID string `json:"explanation_id" jsonschema:"Numeric ID from the end of the bank transaction explanation URL. Not the bank transaction ID."`
}

func registerApproveBankTransactionExplanationTool(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "approve_bank_transaction_explanation"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Approve a transaction explanation in FreeAgent.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input approveBankTransactionExplanationInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("explanation_id", input.ExplanationID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		err := fabank.ApproveTransactionExplanation(ctx, client, input.ExplanationID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"approved": true, "explanation_id": input.ExplanationID}, nil
	})
}
