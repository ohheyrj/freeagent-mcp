// Package expenses provides MCP tools for listing, retrieving and creating FreeAgent expenses.
package expenses

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options controls expense writes. The zero value is read-only.
type Options struct {
	ExpensesCreate bool
}

// Register adds list_expenses and get_expense to server, plus create_expense
// when opts.ExpensesCreate is enabled. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListExpenses(server, client, mu)
	registerGetExpense(server, client, mu)
	registerGetMileageSettings(server, client, mu)
	if opts.ExpensesCreate {
		registerCreateExpense(server, client, mu)
	}
}
