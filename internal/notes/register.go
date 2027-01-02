// Package notes provides MCP tools for notes on contacts and projects.
package notes

import (
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fanotes "github.com/ohheyrj/go-freeagent/notes"
)

// Options controls independent note writes. The zero value is read-only.
type Options struct {
	Create bool
	Update bool
	Delete bool
}

// Register adds note reads and the enabled writes. mu serialises client calls.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListNotes(server, client, mu)
	registerGetNote(server, client, mu)
	if opts.Create {
		registerCreateNote(server, client, mu)
	}
	if opts.Update {
		registerUpdateNote(server, client, mu)
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_note",
			"Delete a FreeAgent note by its note ID.",
			"note_id", func(in noteIDInput) string { return in.NoteID }, fanotes.Delete)
	}
}
