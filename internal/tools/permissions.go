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
	ProjectsCreate                                bool
	ProjectsUpdate                                bool
	TasksCreate                                   bool
	TasksUpdate                                   bool
	ContactsCreate                                bool
	ContactsUpdate                                bool
	CategoriesCreate                              bool
	CategoriesUpdate                              bool
	TimeslipsTimer                                bool
	InvoicesUpdate                                bool
	InvoicesDuplicate                             bool
	InvoicesSetStatus                             bool
	InvoicesConvertToCreditNote                   bool
	CreditNotesCreate                             bool
	CreditNotesUpdate                             bool
	CreditNotesSetStatus                          bool
	CreditNotesDelete                             bool
	CreditNoteReconciliationsCreate               bool
	CreditNoteReconciliationsUpdate               bool
	CreditNoteReconciliationsDelete               bool
	EstimatesCreate                               bool
	EstimatesUpdate                               bool
	EstimatesDuplicate                            bool
	EstimatesSetStatus                            bool
	EstimatesConvertToInvoice                     bool
	EstimatesDelete                               bool
	EstimateItemsCreate                           bool
	EstimateItemsUpdate                           bool
	EstimateItemsDelete                           bool
	PriceListItemsCreate                          bool
	PriceListItemsUpdate                          bool
	PriceListItemsDelete                          bool
	CapitalAssetTypesCreate                       bool
	CapitalAssetTypesUpdate                       bool
	CapitalAssetTypesDelete                       bool
	NotesCreate                                   bool
	NotesUpdate                                   bool
	NotesDelete                                   bool
	PropertiesCreate                              bool
	PropertiesUpdate                              bool
	PropertiesDelete                              bool
	ExpensesUpdate                                bool
	BankStatementsUpload                          bool
	VATReturnsSetPaymentStatus                    bool
	CorporationTaxSetPaymentStatus                bool
	SelfAssessmentSetPaymentStatus                bool
	MTDIncomeTaxSetPaymentStatus                  bool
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
		{"FA_PROJECTS_CREATE", &perms.ProjectsCreate},
		{"FA_PROJECTS_UPDATE", &perms.ProjectsUpdate},
		{"FA_TASKS_CREATE", &perms.TasksCreate},
		{"FA_TASKS_UPDATE", &perms.TasksUpdate},
		{"FA_CONTACTS_CREATE", &perms.ContactsCreate},
		{"FA_CONTACTS_UPDATE", &perms.ContactsUpdate},
		{"FA_CATEGORIES_CREATE", &perms.CategoriesCreate},
		{"FA_CATEGORIES_UPDATE", &perms.CategoriesUpdate},
		{"FA_TIMESLIPS_TIMER", &perms.TimeslipsTimer},
		{"FA_INVOICES_UPDATE", &perms.InvoicesUpdate},
		{"FA_INVOICES_DUPLICATE", &perms.InvoicesDuplicate},
		{"FA_INVOICES_SET_STATUS", &perms.InvoicesSetStatus},
		{"FA_INVOICES_CONVERT_TO_CREDIT_NOTE", &perms.InvoicesConvertToCreditNote},
		{"FA_CREDIT_NOTES_CREATE", &perms.CreditNotesCreate},
		{"FA_CREDIT_NOTES_UPDATE", &perms.CreditNotesUpdate},
		{"FA_CREDIT_NOTES_SET_STATUS", &perms.CreditNotesSetStatus},
		{"FA_CREDIT_NOTES_DELETE", &perms.CreditNotesDelete},
		{"FA_CREDIT_NOTE_RECONCILIATIONS_CREATE", &perms.CreditNoteReconciliationsCreate},
		{"FA_CREDIT_NOTE_RECONCILIATIONS_UPDATE", &perms.CreditNoteReconciliationsUpdate},
		{"FA_CREDIT_NOTE_RECONCILIATIONS_DELETE", &perms.CreditNoteReconciliationsDelete},
		{"FA_ESTIMATES_CREATE", &perms.EstimatesCreate},
		{"FA_ESTIMATES_UPDATE", &perms.EstimatesUpdate},
		{"FA_ESTIMATES_DUPLICATE", &perms.EstimatesDuplicate},
		{"FA_ESTIMATES_SET_STATUS", &perms.EstimatesSetStatus},
		{"FA_ESTIMATES_CONVERT_TO_INVOICE", &perms.EstimatesConvertToInvoice},
		{"FA_ESTIMATES_DELETE", &perms.EstimatesDelete},
		{"FA_ESTIMATE_ITEMS_CREATE", &perms.EstimateItemsCreate},
		{"FA_ESTIMATE_ITEMS_UPDATE", &perms.EstimateItemsUpdate},
		{"FA_ESTIMATE_ITEMS_DELETE", &perms.EstimateItemsDelete},
		{"FA_PRICE_LIST_ITEMS_CREATE", &perms.PriceListItemsCreate},
		{"FA_PRICE_LIST_ITEMS_UPDATE", &perms.PriceListItemsUpdate},
		{"FA_PRICE_LIST_ITEMS_DELETE", &perms.PriceListItemsDelete},
		{"FA_CAPITAL_ASSET_TYPES_CREATE", &perms.CapitalAssetTypesCreate},
		{"FA_CAPITAL_ASSET_TYPES_UPDATE", &perms.CapitalAssetTypesUpdate},
		{"FA_CAPITAL_ASSET_TYPES_DELETE", &perms.CapitalAssetTypesDelete},
		{"FA_NOTES_CREATE", &perms.NotesCreate},
		{"FA_NOTES_UPDATE", &perms.NotesUpdate},
		{"FA_NOTES_DELETE", &perms.NotesDelete},
		{"FA_PROPERTIES_CREATE", &perms.PropertiesCreate},
		{"FA_PROPERTIES_UPDATE", &perms.PropertiesUpdate},
		{"FA_PROPERTIES_DELETE", &perms.PropertiesDelete},
		{"FA_EXPENSES_UPDATE", &perms.ExpensesUpdate},
		{"FA_BANK_STATEMENTS_UPLOAD", &perms.BankStatementsUpload},
		{"FA_VAT_RETURNS_SET_PAYMENT_STATUS", &perms.VATReturnsSetPaymentStatus},
		{"FA_CORPORATION_TAX_SET_PAYMENT_STATUS", &perms.CorporationTaxSetPaymentStatus},
		{"FA_SELF_ASSESSMENT_SET_PAYMENT_STATUS", &perms.SelfAssessmentSetPaymentStatus},
		{"FA_MTD_INCOME_TAX_SET_PAYMENT_STATUS", &perms.MTDIncomeTaxSetPaymentStatus},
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
