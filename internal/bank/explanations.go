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

type listBankTransactionExplanationsInput struct {
	AccountID string `json:"account_id" jsonschema:"FreeAgent account ID returned by list_bank_accounts. Not a bank account number."`
}

func registerListBankTransactionExplanationsTools(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_bank_transaction_explanations"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List bank transaction explanations in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listBankTransactionExplanationsInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("account_id", input.AccountID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()
		explanations, err := fabank.ListTransactionExplanations(ctx, client, input.AccountID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"explanations": explanations}, nil
	})
}

type listBankTransactionExplanationsAttachmentsInput struct {
	ExplanationID string `json:"explanation_id" jsonschema:"Numeric ID from the end of an explanation URL returned by list_bank_transaction_explanations. Not a transaction ID."`
}

func registerListBankTransactionExplanationsAttachmentsTools(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_bank_transaction_explanation_attachments"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List bank transaction explanations attachments in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listBankTransactionExplanationsAttachmentsInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("explanation_id", input.ExplanationID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()
		attachments, err := fabank.ListTransactionExplanationAttachments(ctx, client, input.ExplanationID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"attachments": attachments}, nil
	})
}
