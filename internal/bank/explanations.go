package bank

import (
	"context"
	"fmt"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
	"log/slog"
	"strconv"
	"sync"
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
	}, func(_ context.Context, _ *mcp.CallToolRequest, input listBankTransactionExplanationsInput) (*mcp.CallToolResult, any, error) {
		if id, err := strconv.ParseUint(input.AccountID, 10, 64); err != nil || id == 0 {
			return nil, nil, fmt.Errorf("account_id must be a positive numeric ID")
		}

		mu.Lock()
		defer mu.Unlock()
		explanations, err := client.ListBankTransactionExplanations(input.AccountID)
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
	}, func(_ context.Context, _ *mcp.CallToolRequest, input listBankTransactionExplanationsAttachmentsInput) (*mcp.CallToolResult, any, error) {
		if id, err := strconv.ParseUint(input.ExplanationID, 10, 64); err != nil || id == 0 {
			return nil, nil, fmt.Errorf("explanation_id must be a positive numeric ID")
		}

		mu.Lock()
		defer mu.Unlock()
		attachments, err := client.ListBankTransactionExplanationAttachments(input.ExplanationID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"attachments": attachments}, nil
	})
}
