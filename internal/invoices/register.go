// Package invoices provides read-only MCP tools for listing invoices, retrieving
// invoice details and downloading invoice PDFs. get_invoice_pdf returns an
// embedded application/pdf resource identified by freeagent://invoices/{id}/pdf.
package invoices

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds list_invoices, get_invoice and get_invoice_pdf to server.
// Both lookup tools take the numeric invoice_id, not the invoice reference.
// mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListInvoices(server, client, mu)
	registerGetInvoice(server, client, mu)
	registerGetInvoicePDF(server, client, mu)
}
