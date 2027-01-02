// Package bank provides MCP tools for bank accounts, transactions, and explanations.
package bank

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options controls independent bank statement, transaction and explanation writes.
// The zero value registers only read tools.
type Options struct {
	StatementUpload                bool
	TransactionDelete              bool
	ExplanationDelete              bool
	ExplanationAttachmentDelete    bool
	ExplanationAttachmentDeleteAll bool
	ExplanationAttachmentCreate    bool
	ExplanationCreate              bool
	ExplanationApprove             bool
	ExplanationUpdate              bool
}

// Register adds the bank tools to server. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerBankAccountTools(server, client, mu)
	registerGetBankAccount(server, client, mu)
	registerBankTransactionTools(server, client, mu)
	registerGetBankTransaction(server, client, mu)
	registerListBankTransactionExplanationsTools(server, client, mu)
	registerListBankTransactionExplanationsAttachmentsTools(server, client, mu)
	if opts.StatementUpload {
		registerUploadBankStatement(server, client, mu)
	}
	if opts.ExplanationAttachmentCreate {
		registerCreateExplanationAttachment(server, client, mu)
	}
	if opts.ExplanationCreate {
		registerCreateBankTransactionExplanationTool(server, client, mu)
	}
	if opts.ExplanationApprove {
		registerApproveBankTransactionExplanationTool(server, client, mu)
	}
	if opts.ExplanationUpdate {
		registerUpdateBankTransactionExplanation(server, client, mu)
	}
	registerGetBankTransactionExplanation(server, client, mu)
	registerDeletes(server, client, mu, opts)
}
