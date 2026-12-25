// Package tools registers FreeAgent MCP tools and controls access to payroll and writes.
package tools

import (
	"log/slog"
	"sync"

	"freeagent-mcp/internal/accounting"
	"freeagent-mcp/internal/attachment"
	"freeagent-mcp/internal/bank"
	"freeagent-mcp/internal/bills"
	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/company"
	"freeagent-mcp/internal/contacts"
	"freeagent-mcp/internal/corporationtax"
	"freeagent-mcp/internal/expenses"
	"freeagent-mcp/internal/invoices"
	"freeagent-mcp/internal/journalsets"
	"freeagent-mcp/internal/payroll"
	"freeagent-mcp/internal/selfassessmenttax"
	"freeagent-mcp/internal/tasks"
	"freeagent-mcp/internal/timeslips"
	"freeagent-mcp/internal/users"
	"freeagent-mcp/internal/vatreturns"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Register adds the default read tools and any payroll or write tools enabled by perms.
// The handlers share a mutex to serialise access to client.
func Register(server *mcp.Server, client *freeagent.Client, perms Permissions) {
	var mu sync.Mutex
	registerProjectTools(server, client, &mu)
	registerGetProject(server, client, &mu)
	tasks.Register(server, client, &mu)
	users.Register(server, client, &mu)
	timeslips.Register(server, client, &mu, timeslips.Options{
		Create: perms.TimeslipsCreate,
		Update: perms.TimeslipsUpdate,
		Delete: perms.TimeslipsDelete,
	})
	bank.Register(server, client, &mu, bank.Options{
		ExplanationAttachmentCreate: perms.BankTransactionExplanationAttachmentCreate,
		ExplanationCreate:           perms.BankTransactionExplanationCreate,
		ExplanationApprove:          perms.BankTransactionExplanationApprove,
		ExplanationUpdate:           perms.BankTransactionExplanationUpdate,
	})

	categories.Register(server, client, &mu)
	contacts.Register(server, client, &mu)
	invoices.Register(server, client, &mu, invoices.Options{Create: perms.InvoicesCreate})
	vatreturns.Register(server, client, &mu)
	corporationtax.Register(server, client, &mu)
	selfassessmenttax.Register(server, client, &mu)
	slog.Info("MCP tools registered")
	accounting.Register(server, client, &mu)
	company.Register(server, client, &mu)
	attachment.Register(server, client, &mu)
	expenses.Register(server, client, &mu, expenses.Options{
		ExpensesCreate: perms.ExpensesCreate,
	})
	bills.Register(server, client, &mu, bills.Options{
		Create: perms.BillsCreate,
		Update: perms.BillsUpdate,
		Delete: perms.BillsDelete,
	})
	journalsets.Register(server, client, &mu, journalsets.Options{
		Create: perms.JournalSetsCreate,
		Update: perms.JournalSetsUpdate,
		Delete: perms.JournalSetsDelete,
	})
	payroll.Register(server, client, &mu, payroll.Options{
		Read:             perms.PayrollRead,
		SetPaymentStatus: perms.PayrollSetPaymentStatus,
	})
}
