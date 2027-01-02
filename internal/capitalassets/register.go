// Package capitalassets provides MCP tools for FreeAgent capital assets and their types.
package capitalassets

import (
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facapitalassets "github.com/ohheyrj/go-freeagent/capitalassets"
)

// Options controls capital asset type writes. The zero value is read-only.
type Options struct {
	TypeCreate bool
	TypeUpdate bool
	TypeDelete bool
}

// Register adds capital asset reads and independently enabled asset type writes.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListCapitalAssets(server, client, mu)
	registerGetCapitalAsset(server, client, mu)
	registerListCapitalAssetTypes(server, client, mu)
	registerGetCapitalAssetType(server, client, mu)
	if opts.TypeCreate {
		registerCreateCapitalAssetType(server, client, mu)
	}
	if opts.TypeUpdate {
		registerUpdateCapitalAssetType(server, client, mu)
	}
	if opts.TypeDelete {
		deletion.ByID(server, client, mu, "delete_capital_asset_type",
			"Delete a FreeAgent capital asset type by its capital asset type ID. Requires Full Access.",
			"capital_asset_type_id", func(in capitalAssetTypeInput) string { return in.CapitalAssetTypeID }, facapitalassets.DeleteType)
	}
}
