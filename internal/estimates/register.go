// Package estimates provides MCP tools for reading and managing FreeAgent
// estimates, quotes and proposals. None of its tools can send email.
package estimates

import (
	"log/slog"
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

// Options independently enables estimate writes. The zero value is read-only.
type Options struct {
	// Create permits creating draft estimates.
	Create bool
	// Update permits editing estimate details, but not status or lines.
	Update bool
	// Duplicate permits copying an estimate to a new draft.
	Duplicate bool
	// SetStatus permits marking estimates as draft, sent, approved or rejected.
	SetStatus bool
	// ConvertToInvoice permits creating an invoice from an estimate.
	ConvertToInvoice bool
	// Delete permits deleting whole estimates.
	Delete bool
	// ItemCreate permits adding estimate lines.
	ItemCreate bool
	// ItemUpdate permits editing estimate lines.
	ItemUpdate bool
	// ItemDelete permits deleting estimate lines.
	ItemDelete bool
}

// Register adds the estimate tools to server. mu serialises calls to client.
// Read-only tools are always registered. Write tools require explicit opt-in.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListEstimates(server, client, mu)
	registerGetEstimate(server, client, mu)
	registerGetEstimatePDF(server, client, mu)
	registerGetEstimateDefaultAdditionalText(server, client, mu)

	for _, write := range []struct {
		enabled  bool
		name     string
		register func(*mcp.Server, *freeagent.Client, *sync.Mutex)
	}{
		{opts.Create, "create_estimate", registerCreateEstimate},
		{opts.Update, "update_estimate", registerUpdateEstimate},
		{opts.Duplicate, "duplicate_estimate", registerDuplicateEstimate},
		{opts.SetStatus, "set_estimate_status", registerSetEstimateStatus},
		{opts.ConvertToInvoice, "convert_estimate_to_invoice", registerConvertEstimateToInvoice},
		{opts.Delete, "delete_estimate", registerDeleteEstimate},
		{opts.ItemCreate, "create_estimate_item", registerCreateEstimateItem},
		{opts.ItemUpdate, "update_estimate_item", registerUpdateEstimateItem},
		{opts.ItemDelete, "delete_estimate_item", registerDeleteEstimateItem},
	} {
		if write.enabled {
			write.register(server, client, mu)
			slog.Info("MCP write tool enabled", "tool", write.name)
		}
	}
}

func registerDeleteEstimate(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	deletion.ByID(server, client, mu, "delete_estimate",
		"Delete a FreeAgent estimate by its numeric ID, not its reference.",
		"estimate_id", func(in estimateIDInput) string { return in.EstimateID }, faestimates.Delete)
}

func registerDeleteEstimateItem(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	deletion.ByID(server, client, mu, "delete_estimate_item",
		"Delete one line from a FreeAgent estimate by its item ID, keeping the estimate.",
		"estimate_item_id", func(in estimateItemIDInput) string { return in.EstimateItemID }, faestimates.DeleteItem)
}
