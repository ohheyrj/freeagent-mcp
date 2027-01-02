// Package tools registers FreeAgent MCP tools and controls access to payroll and writes.
package tools

import (
	"log/slog"
	"sync"

	"freeagent-mcp/internal/accounting"
	"freeagent-mcp/internal/accountlocks"
	"freeagent-mcp/internal/attachment"
	"freeagent-mcp/internal/bank"
	"freeagent-mcp/internal/bankfeeds"
	"freeagent-mcp/internal/bills"
	"freeagent-mcp/internal/capitalassets"
	"freeagent-mcp/internal/cashflow"
	"freeagent-mcp/internal/categories"
	"freeagent-mcp/internal/cis"
	"freeagent-mcp/internal/company"
	"freeagent-mcp/internal/contacts"
	"freeagent-mcp/internal/corporationtax"
	"freeagent-mcp/internal/creditnotereconciliations"
	"freeagent-mcp/internal/creditnotes"
	"freeagent-mcp/internal/emailaddresses"
	"freeagent-mcp/internal/estimates"
	"freeagent-mcp/internal/expenses"
	"freeagent-mcp/internal/finalaccountsreports"
	"freeagent-mcp/internal/hirepurchases"
	"freeagent-mcp/internal/invoices"
	"freeagent-mcp/internal/journalsets"
	"freeagent-mcp/internal/notes"
	"freeagent-mcp/internal/payroll"
	"freeagent-mcp/internal/pricelistitems"
	"freeagent-mcp/internal/projects"
	"freeagent-mcp/internal/properties"
	"freeagent-mcp/internal/salestax"
	"freeagent-mcp/internal/salestaxperiods"
	"freeagent-mcp/internal/selfassessmenttax"
	"freeagent-mcp/internal/stockitems"
	"freeagent-mcp/internal/tasks"
	"freeagent-mcp/internal/timeslips"
	"freeagent-mcp/internal/trackinggroups"
	"freeagent-mcp/internal/transactions"
	"freeagent-mcp/internal/users"
	"freeagent-mcp/internal/vatreturns"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Register adds the default read tools and any payroll or write tools enabled by perms.
// The handlers share a mutex to serialise access to client.
func Register(server *mcp.Server, client *freeagent.Client, perms Permissions) {
	var mu sync.Mutex
	projects.Register(server, client, &mu, projects.Options{
		Create: perms.ProjectsCreate,
		Update: perms.ProjectsUpdate,
		Delete: perms.ProjectsDelete,
	})
	tasks.Register(server, client, &mu, tasks.Options{
		Create: perms.TasksCreate,
		Update: perms.TasksUpdate,
		Delete: perms.TasksDelete,
	})
	users.Register(server, client, &mu)
	timeslips.Register(server, client, &mu, timeslips.Options{
		Create: perms.TimeslipsCreate,
		Update: perms.TimeslipsUpdate,
		Delete: perms.TimeslipsDelete,
		Timer:  perms.TimeslipsTimer,
	})
	bank.Register(server, client, &mu, bank.Options{
		TransactionDelete:              perms.BankTransactionsDelete,
		ExplanationDelete:              perms.BankTransactionExplanationDelete,
		ExplanationAttachmentDelete:    perms.BankTransactionExplanationAttachmentDelete,
		ExplanationAttachmentDeleteAll: perms.BankTransactionExplanationAttachmentDeleteAll,
		ExplanationAttachmentCreate:    perms.BankTransactionExplanationAttachmentCreate,
		ExplanationCreate:              perms.BankTransactionExplanationCreate,
		ExplanationApprove:             perms.BankTransactionExplanationApprove,
		ExplanationUpdate:              perms.BankTransactionExplanationUpdate,
		StatementUpload:                perms.BankStatementsUpload,
	})

	categories.Register(server, client, &mu, categories.Options{
		Create: perms.CategoriesCreate,
		Update: perms.CategoriesUpdate,
		Delete: perms.CategoriesDelete,
	})
	contacts.Register(server, client, &mu, contacts.Options{
		Create: perms.ContactsCreate,
		Update: perms.ContactsUpdate,
		Delete: perms.ContactsDelete,
	})
	invoices.Register(server, client, &mu, invoices.Options{
		Create:              perms.InvoicesCreate,
		Update:              perms.InvoicesUpdate,
		Duplicate:           perms.InvoicesDuplicate,
		SetStatus:           perms.InvoicesSetStatus,
		ConvertToCreditNote: perms.InvoicesConvertToCreditNote,
		Delete:              perms.InvoicesDelete,
	})
	vatreturns.Register(server, client, &mu, vatreturns.Options{SetPaymentStatus: perms.VATReturnsSetPaymentStatus})
	corporationtax.Register(server, client, &mu, corporationtax.Options{SetPaymentStatus: perms.CorporationTaxSetPaymentStatus})
	selfassessmenttax.Register(server, client, &mu, selfassessmenttax.Options{
		SetPaymentStatus:    perms.SelfAssessmentSetPaymentStatus,
		SetMTDPaymentStatus: perms.MTDIncomeTaxSetPaymentStatus,
	})
	accounting.Register(server, client, &mu)
	company.Register(server, client, &mu)
	attachment.Register(server, client, &mu, attachment.Options{Delete: perms.AttachmentsDelete})
	expenses.Register(server, client, &mu, expenses.Options{
		ExpensesCreate: perms.ExpensesCreate,
		Update:         perms.ExpensesUpdate,
		Delete:         perms.ExpensesDelete,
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

	accountlocks.Register(server, client, &mu)
	bankfeeds.Register(server, client, &mu)
	cashflow.Register(server, client, &mu)
	cis.Register(server, client, &mu)
	emailaddresses.Register(server, client, &mu)
	finalaccountsreports.Register(server, client, &mu)
	hirepurchases.Register(server, client, &mu)
	salestax.Register(server, client, &mu)
	salestaxperiods.Register(server, client, &mu)
	stockitems.Register(server, client, &mu)
	trackinggroups.Register(server, client, &mu)
	transactions.Register(server, client, &mu)
	capitalassets.Register(server, client, &mu, capitalassets.Options{
		TypeCreate: perms.CapitalAssetTypesCreate,
		TypeUpdate: perms.CapitalAssetTypesUpdate,
		TypeDelete: perms.CapitalAssetTypesDelete,
	})
	creditnotes.Register(server, client, &mu, creditnotes.Options{
		Create:    perms.CreditNotesCreate,
		Update:    perms.CreditNotesUpdate,
		SetStatus: perms.CreditNotesSetStatus,
		Delete:    perms.CreditNotesDelete,
	})
	creditnotereconciliations.Register(server, client, &mu, creditnotereconciliations.Options{
		Create: perms.CreditNoteReconciliationsCreate,
		Update: perms.CreditNoteReconciliationsUpdate,
		Delete: perms.CreditNoteReconciliationsDelete,
	})
	estimates.Register(server, client, &mu, estimates.Options{
		Create:           perms.EstimatesCreate,
		Update:           perms.EstimatesUpdate,
		Duplicate:        perms.EstimatesDuplicate,
		SetStatus:        perms.EstimatesSetStatus,
		ConvertToInvoice: perms.EstimatesConvertToInvoice,
		Delete:           perms.EstimatesDelete,
		ItemCreate:       perms.EstimateItemsCreate,
		ItemUpdate:       perms.EstimateItemsUpdate,
		ItemDelete:       perms.EstimateItemsDelete,
	})
	pricelistitems.Register(server, client, &mu, pricelistitems.Options{
		Create: perms.PriceListItemsCreate,
		Update: perms.PriceListItemsUpdate,
		Delete: perms.PriceListItemsDelete,
	})
	notes.Register(server, client, &mu, notes.Options{
		Create: perms.NotesCreate,
		Update: perms.NotesUpdate,
		Delete: perms.NotesDelete,
	})
	properties.Register(server, client, &mu, properties.Options{
		Create: perms.PropertiesCreate,
		Update: perms.PropertiesUpdate,
		Delete: perms.PropertiesDelete,
	})
	slog.Info("MCP tools registered")
}
