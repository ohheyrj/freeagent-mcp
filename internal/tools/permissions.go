package tools

import (
	"fmt"
	"log/slog"
	"os"
)

// Permissions controls writes and access to payroll data. The zero value
// enables only the default read tools and excludes payroll.
type Permissions struct {
	AttachmentsDelete                             bool
	BankTransactionsDelete                        bool
	BankTransactionExplanationDelete              bool
	BankTransactionExplanationAttachmentDelete    bool
	BankTransactionExplanationAttachmentDeleteAll bool
	CategoriesDelete                              bool
	ContactsDelete                                bool
	ExpensesDelete                                bool
	InvoicesDelete                                bool
	ProjectsDelete                                bool
	TasksDelete                                   bool
	TimeslipsCreate                               bool
	TimeslipsUpdate                               bool
	TimeslipsDelete                               bool
	BankTransactionExplanationCreate              bool
	BankTransactionExplanationApprove             bool
	BankTransactionExplanationUpdate              bool
	ExpensesCreate                                bool
	BillsCreate                                   bool
	BillsUpdate                                   bool
	BillsDelete                                   bool
	JournalSetsCreate                             bool
	JournalSetsUpdate                             bool
	JournalSetsDelete                             bool
	InvoicesCreate                                bool
	BankTransactionExplanationAttachmentCreate    bool
	PayrollRead                                   bool
	PayrollSetPaymentStatus                       bool
}

func readBoolEnv(name string) (bool, error) {
	switch value := os.Getenv(name); value {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, fmt.Errorf("%s must be true or false, got %q", name, value)
	}
}

// LoadPermissions reads the FA_* tool permissions from the environment.
// Only "true" grants a permission. Empty and "false" disable it. Any other value
// returns an error and zero permissions.
func LoadPermissions() (Permissions, error) {
	var perms Permissions

	flags := []struct {
		name string
		dest *bool
	}{
		{"FA_ATTACHMENTS_DELETE", &perms.AttachmentsDelete},
		{"FA_BANK_TRANSACTIONS_DELETE", &perms.BankTransactionsDelete},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_DELETE", &perms.BankTransactionExplanationDelete},
		{"FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE", &perms.BankTransactionExplanationAttachmentDelete},
		{"FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE_ALL", &perms.BankTransactionExplanationAttachmentDeleteAll},
		{"FA_CATEGORIES_DELETE", &perms.CategoriesDelete},
		{"FA_CONTACTS_DELETE", &perms.ContactsDelete},
		{"FA_EXPENSES_DELETE", &perms.ExpensesDelete},
		{"FA_INVOICES_DELETE", &perms.InvoicesDelete},
		{"FA_PROJECTS_DELETE", &perms.ProjectsDelete},
		{"FA_TASKS_DELETE", &perms.TasksDelete},
		{"FA_TIMESLIPS_CREATE", &perms.TimeslipsCreate},
		{"FA_TIMESLIPS_UPDATE", &perms.TimeslipsUpdate},
		{"FA_TIMESLIPS_DELETE", &perms.TimeslipsDelete},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_CREATE", &perms.BankTransactionExplanationCreate},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_APPROVE", &perms.BankTransactionExplanationApprove},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_UPDATE", &perms.BankTransactionExplanationUpdate},
		{"FA_EXPENSES_CREATE", &perms.ExpensesCreate},
		{"FA_BILLS_CREATE", &perms.BillsCreate},
		{"FA_BILLS_UPDATE", &perms.BillsUpdate},
		{"FA_BILLS_DELETE", &perms.BillsDelete},
		{"FA_JOURNAL_SETS_CREATE", &perms.JournalSetsCreate},
		{"FA_JOURNAL_SETS_UPDATE", &perms.JournalSetsUpdate},
		{"FA_JOURNAL_SETS_DELETE", &perms.JournalSetsDelete},
		{"FA_INVOICES_CREATE", &perms.InvoicesCreate},
		{"FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_CREATE", &perms.BankTransactionExplanationAttachmentCreate},
		{"FA_PAYROLL_READ", &perms.PayrollRead},
		{"FA_PAYROLL_SET_PAYMENT_STATUS", &perms.PayrollSetPaymentStatus},
	}

	for _, flag := range flags {
		enabled, err := readBoolEnv(flag.name)
		if err != nil {
			return Permissions{}, err
		}
		*flag.dest = enabled
	}

	slog.Info("Tool permissions loaded", "permissions", perms)
	return perms, nil
}
