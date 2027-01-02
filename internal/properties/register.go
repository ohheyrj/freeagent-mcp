// Package properties provides MCP tools for a landlord's properties.
package properties

import (
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faproperties "github.com/ohheyrj/go-freeagent/properties"
)

// Options controls independent property writes. The zero value is read-only.
type Options struct {
	Create bool
	Update bool
	Delete bool
}

// Register adds property reads and the enabled writes. mu serialises client calls.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListProperties(server, client, mu)
	registerGetProperty(server, client, mu)
	if opts.Create {
		registerCreateProperty(server, client, mu)
	}
	if opts.Update {
		registerUpdateProperty(server, client, mu)
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_property",
			"Delete a FreeAgent property by its property ID.",
			"property_id", func(in propertyIDInput) string { return in.PropertyID }, faproperties.Delete)
	}
}
