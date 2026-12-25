package bank

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabank "github.com/ohheyrj/go-freeagent/bank"

	"freeagent-mcp/internal/deletion"
	"freeagent-mcp/internal/ids"
)

// registerDeletes gates each operation separately, especially single and bulk file removal.
func registerDeletes(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	if opts.TransactionDelete {
		deletion.ByID(server, client, mu, "delete_bank_transaction",
			"Delete a fully unexplained FreeAgent bank transaction by transaction ID. This removes the transaction itself, not just an explanation.",
			"transaction_id", func(in getBankTransactionInput) string { return in.TransactionID }, fabank.DeleteTransaction)
	}
	if opts.ExplanationDelete {
		deletion.ByID(server, client, mu, "delete_bank_transaction_explanation",
			"Delete one explanation by explanation ID, keeping the underlying bank transaction.",
			"explanation_id", func(in getBankTransactionExplanationInput) string { return in.ExplanationID }, fabank.DeleteTransactionExplanation)
	}
	if opts.ExplanationAttachmentDelete {
		registerDeleteExplanationAttachment(server, client, mu)
	}
	if opts.ExplanationAttachmentDeleteAll {
		deletion.ByID(server, client, mu, "delete_all_bank_transaction_explanation_attachments",
			"Delete ALL attachments from one bank transaction explanation, keeping the explanation. Do not use to remove a single file.",
			"explanation_id", func(in getBankTransactionExplanationInput) string { return in.ExplanationID }, fabank.DeleteAllTransactionExplanationAttachments)
	}
}

// deleteExplanationAttachmentInput requires both IDs; an absent attachment ID never means all files.
type deleteExplanationAttachmentInput struct {
	ExplanationID string `json:"explanation_id" jsonschema:"Numeric explanation ID, not the bank transaction ID."`
	AttachmentID  string `json:"attachment_id" jsonschema:"Numeric ID from the attachment URL returned by list_bank_transaction_explanation_attachments for this explanation."`
}

// registerDeleteExplanationAttachment removes one file and preserves the other attachments.
func registerDeleteExplanationAttachment(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "delete_bank_transaction_explanation_attachment"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Remove one attachment from a bank transaction explanation immediately without confirmation. Other attachments are left unchanged.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input deleteExplanationAttachmentInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("explanation_id", input.ExplanationID); err != nil {
			return nil, nil, err
		}
		if err := ids.ValidatePositive("attachment_id", input.AttachmentID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		if err := fabank.DeleteTransactionExplanationAttachment(ctx, client, input.ExplanationID, input.AttachmentID); err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"deleted": true, "explanation_id": input.ExplanationID, "attachment_id": input.AttachmentID}, nil
	})
}
