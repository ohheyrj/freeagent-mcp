// Package creditnotes provides MCP tools for reading and managing credit notes.
// No tool sends email. get_credit_note_pdf returns an embedded application/pdf
// resource identified by freeagent://credit_notes/{id}/pdf.
package creditnotes

import (
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facreditnotes "github.com/ohheyrj/go-freeagent/creditnotes"
)

// Options independently enables credit note writes. The zero value enables only reads.
type Options struct {
	// Create permits creating draft credit notes.
	Create bool
	// Update permits editing credit notes and adding, changing or removing lines.
	Update bool
	// SetStatus permits marking credit notes as sent or draft.
	SetStatus bool
	// Delete permits deleting credit notes without a confirmation prompt.
	Delete bool
}

// Register adds credit note reads and opt-in writes. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListCreditNotes(server, client, mu)
	registerGetCreditNote(server, client, mu)
	registerGetCreditNotePDF(server, client, mu)
	if opts.Create {
		registerCreateCreditNote(server, client, mu)
	}
	if opts.Update {
		registerUpdateCreditNote(server, client, mu)
	}
	if opts.SetStatus {
		registerSetCreditNoteStatus(server, client, mu)
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_credit_note",
			"Delete a FreeAgent credit note by its numeric ID, not its reference.",
			"credit_note_id", func(in getInput) string { return in.CreditNoteID }, facreditnotes.Delete)
	}
}
