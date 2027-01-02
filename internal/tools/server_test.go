package tools

import (
	"strings"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func TestToolDiscovery(t *testing.T) {
	tools := listToolsForTest(t, Permissions{})
	want := []string{
		"list_projects", "get_project", "list_tasks", "get_task", "list_timeslips", "get_timeslip",
		"list_users", "get_user", "get_current_user",
		"list_bills", "get_bill",
		"list_journal_sets", "get_journal_set", "get_journal_set_opening_balances",
		"list_expenses", "get_expense", "get_mileage_settings",
		"list_bank_accounts", "get_bank_account", "list_bank_transactions", "get_bank_transaction",
		"list_bank_transaction_explanations", "get_bank_transaction_explanation",
		"list_bank_transaction_explanation_attachments", "get_attachment", "get_attachment_content",
		"list_categories", "get_category", "list_contacts", "get_contact", "list_invoices", "get_invoice", "get_invoice_pdf",
		"get_invoice_timeline", "get_invoice_default_additional_text", "list_recurring_invoices", "get_recurring_invoice",
		"get_balance_sheet_opening_balances", "get_trial_balance_opening_balances",
		"get_balance_sheet", "get_profit_and_loss", "get_trial_balance_summary",
		"get_company_information", "list_business_categories", "get_tax_timeline",
		"list_vat_returns", "get_vat_return",
		"list_corporation_tax_returns", "get_corporation_tax_return",
		"list_self_assessment_returns", "get_self_assessment_return",
		"list_account_locks", "list_bank_feeds", "get_bank_feed",
		"list_capital_assets", "get_capital_asset", "list_capital_asset_types", "get_capital_asset_type",
		"get_cashflow", "list_cis_bands", "get_cis_settings", "list_email_addresses",
		"list_credit_notes", "get_credit_note", "get_credit_note_pdf",
		"list_credit_note_reconciliations", "get_credit_note_reconciliation",
		"list_estimates", "get_estimate", "get_estimate_pdf", "get_estimate_default_additional_text",
		"list_final_accounts_reports", "get_final_accounts_report",
		"list_hire_purchases", "get_hire_purchase", "list_notes", "get_note",
		"list_price_list_items", "get_price_list_item", "list_properties", "get_property",
		"list_sales_tax_rates", "list_sales_tax_periods", "get_sales_tax_period",
		"list_stock_items", "get_stock_item", "list_tracking_groups", "get_tracking_group",
		"list_accounting_transactions", "get_accounting_transaction",
		"list_income_tax_returns", "list_mtd_income_tax_returns", "get_mtd_income_tax_return",
	}
	if len(tools) != len(want) {
		t.Errorf("expected %d tools, got %d", len(want), len(tools))
	}

	listed := make(map[string]bool)
	for _, tool := range tools {
		listed[tool.Name] = true
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q is not marked read-only", tool.Name)
		}
	}
	for _, name := range want {
		if !listed[name] {
			t.Errorf("tool %q is not discoverable by default", name)
		}
	}
}

func TestWriteToolDiscovery(t *testing.T) {
	flags := []struct {
		env, tool string
	}{
		{"FA_ATTACHMENTS_DELETE", "delete_attachment"},
		{"FA_BANK_TRANSACTIONS_DELETE", "delete_bank_transaction"},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_DELETE", "delete_bank_transaction_explanation"},
		{"FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE", "delete_bank_transaction_explanation_attachment"},
		{"FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_DELETE_ALL", "delete_all_bank_transaction_explanation_attachments"},
		{"FA_CATEGORIES_DELETE", "delete_category"},
		{"FA_CONTACTS_DELETE", "delete_contact"},
		{"FA_EXPENSES_DELETE", "delete_expense"},
		{"FA_INVOICES_DELETE", "delete_invoice"},
		{"FA_PROJECTS_DELETE", "delete_project"},
		{"FA_TASKS_DELETE", "delete_task"},
		{"FA_INVOICES_CREATE", "create_invoice"},
		{"FA_BANK_TRANSACTION_EXPLANATION_ATTACHMENTS_CREATE", "create_bank_transaction_explanation_attachment"},
		{"FA_PAYROLL_SET_PAYMENT_STATUS", "set_payroll_payment_status"},
		{"FA_TIMESLIPS_CREATE", "create_timeslip"},
		{"FA_BILLS_CREATE", "create_bill"},
		{"FA_BILLS_UPDATE", "update_bill"},
		{"FA_BILLS_DELETE", "delete_bill"},
		{"FA_JOURNAL_SETS_CREATE", "create_journal_set"},
		{"FA_JOURNAL_SETS_UPDATE", "update_journal_set"},
		{"FA_JOURNAL_SETS_DELETE", "delete_journal_set"},
		{"FA_EXPENSES_CREATE", "create_expense"},
		{"FA_TIMESLIPS_UPDATE", "update_timeslip"},
		{"FA_TIMESLIPS_DELETE", "delete_timeslip"},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_CREATE", "create_bank_transaction_explanation"},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_APPROVE", "approve_bank_transaction_explanation"},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_UPDATE", "update_bank_transaction_explanation"},
		{"FA_PROJECTS_CREATE", "create_project"},
		{"FA_PROJECTS_UPDATE", "update_project"},
		{"FA_TASKS_CREATE", "create_task"},
		{"FA_TASKS_UPDATE", "update_task"},
		{"FA_CONTACTS_CREATE", "create_contact"},
		{"FA_CONTACTS_UPDATE", "update_contact"},
		{"FA_CATEGORIES_CREATE", "create_category"},
		{"FA_CATEGORIES_UPDATE", "update_category"},
		{"FA_TIMESLIPS_TIMER", "start_timeslip_timer"},
		{"FA_TIMESLIPS_TIMER", "stop_timeslip_timer"},
		{"FA_INVOICES_UPDATE", "update_invoice"},
		{"FA_INVOICES_DUPLICATE", "duplicate_invoice"},
		{"FA_INVOICES_SET_STATUS", "set_invoice_status"},
		{"FA_INVOICES_CONVERT_TO_CREDIT_NOTE", "convert_invoice_to_credit_note"},
		{"FA_CREDIT_NOTES_CREATE", "create_credit_note"},
		{"FA_CREDIT_NOTES_UPDATE", "update_credit_note"},
		{"FA_CREDIT_NOTES_SET_STATUS", "set_credit_note_status"},
		{"FA_CREDIT_NOTES_DELETE", "delete_credit_note"},
		{"FA_CREDIT_NOTE_RECONCILIATIONS_CREATE", "create_credit_note_reconciliation"},
		{"FA_CREDIT_NOTE_RECONCILIATIONS_UPDATE", "update_credit_note_reconciliation"},
		{"FA_CREDIT_NOTE_RECONCILIATIONS_DELETE", "delete_credit_note_reconciliation"},
		{"FA_ESTIMATES_CREATE", "create_estimate"},
		{"FA_ESTIMATES_UPDATE", "update_estimate"},
		{"FA_ESTIMATES_DUPLICATE", "duplicate_estimate"},
		{"FA_ESTIMATES_SET_STATUS", "set_estimate_status"},
		{"FA_ESTIMATES_CONVERT_TO_INVOICE", "convert_estimate_to_invoice"},
		{"FA_ESTIMATES_DELETE", "delete_estimate"},
		{"FA_ESTIMATE_ITEMS_CREATE", "create_estimate_item"},
		{"FA_ESTIMATE_ITEMS_UPDATE", "update_estimate_item"},
		{"FA_ESTIMATE_ITEMS_DELETE", "delete_estimate_item"},
		{"FA_PRICE_LIST_ITEMS_CREATE", "create_price_list_item"},
		{"FA_PRICE_LIST_ITEMS_UPDATE", "update_price_list_item"},
		{"FA_PRICE_LIST_ITEMS_DELETE", "delete_price_list_item"},
		{"FA_CAPITAL_ASSET_TYPES_CREATE", "create_capital_asset_type"},
		{"FA_CAPITAL_ASSET_TYPES_UPDATE", "update_capital_asset_type"},
		{"FA_CAPITAL_ASSET_TYPES_DELETE", "delete_capital_asset_type"},
		{"FA_NOTES_CREATE", "create_note"},
		{"FA_NOTES_UPDATE", "update_note"},
		{"FA_NOTES_DELETE", "delete_note"},
		{"FA_PROPERTIES_CREATE", "create_property"},
		{"FA_PROPERTIES_UPDATE", "update_property"},
		{"FA_PROPERTIES_DELETE", "delete_property"},
		{"FA_EXPENSES_UPDATE", "update_expense"},
		{"FA_BANK_STATEMENTS_UPLOAD", "upload_bank_statement"},
		{"FA_VAT_RETURNS_SET_PAYMENT_STATUS", "set_vat_return_payment_status"},
		{"FA_CORPORATION_TAX_SET_PAYMENT_STATUS", "set_corporation_tax_payment_status"},
		{"FA_SELF_ASSESSMENT_SET_PAYMENT_STATUS", "set_self_assessment_payment_status"},
		{"FA_MTD_INCOME_TAX_SET_PAYMENT_STATUS", "set_mtd_income_tax_payment_status"},
	}
	toolEnv := make(map[string]string)
	for _, flag := range flags {
		t.Setenv(flag.env, "false")
		toolEnv[flag.tool] = flag.env
	}

	for _, flag := range flags {
		for _, value := range []string{"false", "true"} {
			t.Run(flag.tool+"/"+value, func(t *testing.T) {
				t.Setenv(flag.env, value)
				perms, err := LoadPermissions()
				if err != nil {
					t.Fatalf("load permissions: %v", err)
				}

				enabled := value == "true"
				listed := make(map[string]bool)
				for _, tool := range listToolsForTest(t, perms) {
					listed[tool.Name] = true

					// Only the enabled tool may be advertised as writable.
					isEnabledTool := enabled && toolEnv[tool.Name] == flag.env
					if isEnabledTool && strings.HasPrefix(tool.Name, "delete_") && (tool.Annotations == nil || tool.Annotations.DestructiveHint == nil || !*tool.Annotations.DestructiveHint) {
						t.Errorf("%s must be explicitly marked destructive", tool.Name)
					}
					wantReadOnly := !isEnabledTool
					readOnly := tool.Annotations != nil && tool.Annotations.ReadOnlyHint
					if readOnly != wantReadOnly {
						t.Errorf("%q read-only hint = %t, want %t", tool.Name, readOnly, wantReadOnly)
					}
				}

				// Check visibility by name, even if a disabled tool is marked read-only.
				for _, writeTool := range flags {
					wantListed := enabled && writeTool.env == flag.env
					if gotListed := listed[writeTool.tool]; gotListed != wantListed {
						t.Errorf("%s=%s: %q discoverable = %t, want %t", flag.env, value, writeTool.tool, gotListed, wantListed)
					}
				}
			})
		}
	}
}

func TestPayrollToolDiscovery(t *testing.T) {
	for _, tc := range []struct {
		name, read, write string
	}{
		{"disabled", "", ""},
		{"read only", "true", "false"},
		{"write only", "false", "true"},
		{"both", "true", "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FA_PAYROLL_READ", tc.read)
			t.Setenv("FA_PAYROLL_SET_PAYMENT_STATUS", tc.write)
			perms, err := LoadPermissions()
			if err != nil {
				t.Fatal(err)
			}
			listed := make(map[string]*mcp.Tool)
			for _, tool := range listToolsForTest(t, perms) {
				listed[tool.Name] = tool
			}
			for _, name := range []string{"list_payroll", "get_payroll", "list_payroll_profiles", "set_payroll_payment_status"} {
				read := name != "set_payroll_payment_status"
				want := tc.read == "true"
				if !read {
					want = tc.write == "true"
				}
				tool, ok := listed[name]
				if ok != want {
					t.Errorf("%s discoverable = %t, want %t", name, ok, want)
				}
				if ok && (tool.Annotations == nil || tool.Annotations.ReadOnlyHint != read) {
					t.Errorf("%s: expected read-only hint %t", name, read)
				}
			}
		})
	}
}

func listToolsForTest(t *testing.T, perms Permissions) []*mcp.Tool {
	t.Helper()
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, &freeagent.Client{}, perms)
	})

	result, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	return result.Tools
}
