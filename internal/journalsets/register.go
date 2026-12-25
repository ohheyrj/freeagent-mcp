// Package journalsets provides MCP tools for FreeAgent journal sets and opening balances.
package journalsets

import (
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options enables independent journal set writes. The zero value is read-only.
type Options struct {
	Create bool
	// Update includes removing individual journal entries.
	Update bool
	// Delete permits removing entire journal sets.
	Delete bool
}

// Register adds journal set reads and the writes enabled by opts. mu serialises client calls.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListJournalSets(server, client, mu)
	registerGetJournalSet(server, client, mu)
	registerGetJournalSetOpeningBalances(server, client, mu)
	if opts.Create {
		registerCreateJournalSet(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "create_journal_set")
	}
	if opts.Update {
		registerUpdateJournalSet(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "update_journal_set")
	}
	if opts.Delete {
		registerDeleteJournalSet(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "delete_journal_set")
	}
}
