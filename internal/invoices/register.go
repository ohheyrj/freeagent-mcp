// Package invoices provides MCP tools for reading and managing invoices.
// No tool sends email. get_invoice_pdf returns an embedded application/pdf
// resource identified by freeagent://invoices/{id}/pdf.
package invoices

import (
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

// Options independently enables invoice writes. The zero value enables only reads.
type Options struct {
	Create, Delete bool
	// Update permits editing invoices and adding, changing or removing lines.
	Update bool
	// Duplicate permits copying an invoice to a new draft.
	Duplicate bool
	// SetStatus permits marking invoices as sent, draft or cancelled.
	SetStatus bool
	// ConvertToCreditNote permits converting draft negative invoices.
	ConvertToCreditNote bool
}

// Register adds invoice reads and opt-in writes.
// mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerReads(server, client, mu)
	if opts.Create {
		registerCreateInvoice(server, client, mu)
	}
	if opts.Update {
		registerUpdateInvoice(server, client, mu)
	}
	if opts.Duplicate {
		registerDuplicateInvoice(server, client, mu)
	}
	if opts.SetStatus {
		registerSetInvoiceStatus(server, client, mu)
	}
	if opts.ConvertToCreditNote {
		registerConvertInvoiceToCreditNote(server, client, mu)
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
