// Package invoices provides MCP tools for reading invoices and creating drafts.
// get_invoice_pdf returns an
// embedded application/pdf resource identified by freeagent://invoices/{id}/pdf.
package invoices

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options controls draft creation. The zero value enables only reads.
type Options struct{ Create bool }

// Register adds invoice reads and optionally draft creation.
// mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerReads(server, client, mu)
	if opts.Create {
		registerCreateInvoice(server, client, mu)
	}
}

func registerReads(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListInvoices(server, client, mu)
	registerGetInvoice(server, client, mu)
	registerGetInvoicePDF(server, client, mu)
	registerGetInvoiceTimeline(server, client, mu)
	registerGetInvoiceDefaultAdditionalText(server, client, mu)
	registerListRecurringInvoices(server, client, mu)
	registerGetRecurringInvoice(server, client, mu)
}
