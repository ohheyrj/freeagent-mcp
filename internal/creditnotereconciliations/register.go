// Package creditnotereconciliations provides MCP tools for amounts applied from
// credit notes to invoices.
package creditnotereconciliations

import (
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fareconciliations "github.com/ohheyrj/go-freeagent/creditnotereconciliations"
)

// Options independently enables reconciliation writes. The zero value enables only reads.
type Options struct {
	// Create permits applying credit notes to invoices.
	Create bool
	// Update permits changing existing reconciliations.
	Update bool
	// Delete permits deleting reconciliations without a confirmation prompt.
	Delete bool
}

// Register adds credit note reconciliation reads and opt-in writes.
// mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListReconciliations(server, client, mu)
	registerGetReconciliation(server, client, mu)
	if opts.Create {
		registerCreateReconciliation(server, client, mu)
	}
	if opts.Update {
		registerUpdateReconciliation(server, client, mu)
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_credit_note_reconciliation",
			"Delete a FreeAgent credit note reconciliation by its numeric ID, not the invoice or credit note ID.",
			"credit_note_reconciliation_id", func(in getInput) string { return in.ReconciliationID }, fareconciliations.Delete)
	}
}
