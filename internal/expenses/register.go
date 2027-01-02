// Package expenses provides MCP tools for reading, creating, updating and deleting FreeAgent expenses.
package expenses

import (
	"sync"

	"freeagent-mcp/internal/deletion"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faexpenses "github.com/ohheyrj/go-freeagent/expenses"
)

// Options controls expense writes. The zero value is read-only.
type Options struct {
	ExpensesCreate bool
	Update         bool
	Delete         bool
}

// Register adds expense reads and independently enabled writes. mu serialises client calls.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListExpenses(server, client, mu)
	registerGetExpense(server, client, mu)
	registerGetMileageSettings(server, client, mu)
	if opts.ExpensesCreate {
		registerCreateExpense(server, client, mu)
	}
	if opts.Update {
		registerUpdateExpense(server, client, mu)
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_expense",
			"Delete a FreeAgent expense by its expense ID.",
			"expense_id", func(in getExpenseInput) string { return in.ExpenseID }, faexpenses.Delete)
	}
}
