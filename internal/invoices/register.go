// Package invoices provides MCP tools for reading, creating and deleting invoices.
// get_invoice_pdf returns an
// embedded application/pdf resource identified by freeagent://invoices/{id}/pdf.
package invoices

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"

	"freeagent-mcp/internal/deletion"
)

// Options controls draft creation and deletion. The zero value enables only reads.
type Options struct{ Create, Delete bool }

// Register adds invoice reads and opt-in draft creation and deletion.
// mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerReads(server, client, mu)
	if opts.Create {
		registerCreateInvoice(server, client, mu)
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_invoice",
			"Delete a FreeAgent invoice by its numeric ID, not its reference.",
			"invoice_id", func(in getInput) string { return in.InvoiceID }, fainvoices.Delete)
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
