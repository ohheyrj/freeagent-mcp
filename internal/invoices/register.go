// Package invoices provides read-only MCP tools for standard and recurring invoices, retrieving
// invoice details and downloading invoice PDFs. get_invoice_pdf returns an
// embedded application/pdf resource identified by freeagent://invoices/{id}/pdf.
package invoices

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Register adds read-only invoice, timeline, default text and recurring invoice tools.
// mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListInvoices(server, client, mu)
	registerGetInvoice(server, client, mu)
	registerGetInvoicePDF(server, client, mu)
	registerGetInvoiceTimeline(server, client, mu)
	registerGetInvoiceDefaultAdditionalText(server, client, mu)
	registerListRecurringInvoices(server, client, mu)
	registerGetRecurringInvoice(server, client, mu)
}
