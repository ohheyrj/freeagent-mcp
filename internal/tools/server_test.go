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
	}
	for _, flag := range flags {
		t.Setenv(flag.env, "false")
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
					isEnabledTool := enabled && tool.Name == flag.tool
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
					wantListed := enabled && writeTool.tool == flag.tool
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
			for _, name := range []string{"list_payroll", "get_payroll", "set_payroll_payment_status"} {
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
