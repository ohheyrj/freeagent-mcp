// Package contacts provides MCP tools for reading and deleting contacts.
package contacts

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facontacts "github.com/ohheyrj/go-freeagent/contacts"

	"freeagent-mcp/internal/deletion"
)

// Options controls contact deletion. The zero value is read-only.
type Options struct{ Delete bool }

// Register adds contact reads and optionally deletion. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerReads(server, client, mu)
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_contact",
			"Delete a FreeAgent contact by its contact ID.",
			"contact_id", func(in getContactInput) string { return in.ContactID }, facontacts.Delete)
	}
}

func registerReads(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetContact(server, client, mu)
	registerListContacts(server, client, mu)
}
