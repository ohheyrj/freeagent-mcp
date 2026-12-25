package tools

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"

	"freeagent-mcp/internal/tasks"
	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func TestListProjects(t *testing.T) {
	session := testutil.NewGETSession(t, registerProjectTools, "/projects?page=1&per_page=100&view=completed",
		`{"projects":[{"name":"Website","status":"Completed"}]}`)
	output := testutil.CallToolOK(t, session, "list_projects", map[string]string{"view": "completed"})
	project := testutil.SingleRow(t, output, "projects")
	if project["name"] != "Website" || project["status"] != "Completed" {
		t.Errorf("unexpected project: %#v", project)
	}
}

func TestListTasks(t *testing.T) {
	path := "/tasks?page=1&per_page=100&project=" + url.QueryEscape(freeagent.DefaultBaseURL+"/projects/42")
	session := testutil.NewGETSession(t, tasks.Register, path, `{"tasks":[{"name":"Design"}]}`)
	output := testutil.CallToolOK(t, session, "list_tasks", map[string]string{"project_id": "42"})
	task := testutil.SingleRow(t, output, "tasks")
	if task["name"] != "Design" {
		t.Errorf("unexpected task: %#v", task)
	}
}

func TestReadToolsRejectInvalidInput(t *testing.T) {
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid input reached FreeAgent: %s %s", r.Method, r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, testutil.NewClient(t, transport), Permissions{})
	})
	for _, tc := range []struct {
		tool string
		args map[string]string
		want string
	}{
		{"get_balance_sheet", map[string]string{"as_at_date": "2025-02-29"}, "as_at_date must be a valid date"},
		{"get_trial_balance_summary", map[string]string{"from_date": "2025-01-01"}, "to_date is required when from_date is provided"},
		{"get_trial_balance_summary", map[string]string{"to_date": "2025-02-30"}, "to_date must be a valid date"},
		{"get_trial_balance_summary", map[string]string{"from_date": "2025-02-01", "to_date": "2025-01-31"}, "from_date must be on or before to_date"},
		{"get_contact", map[string]string{"contact_id": "0"}, "contact_id must be a positive numeric ID"},
		{"list_contacts", map[string]string{"view": "unknown"}, "invalid contact view"},
		{"get_project", map[string]string{"project_id": "-1"}, "project_id must be a positive numeric ID"},
		{"list_projects", map[string]string{"view": "unknown"}, "invalid view"},
		{"get_category", map[string]string{"nominal_code": "285-"}, "invalid nominal code"},
		{"get_user", map[string]string{"user_id": "0"}, "user_id must be a positive numeric ID"},
		{"get_timeslip", map[string]string{"timeslip_id": "0"}, "timeslip_id must be a positive numeric ID"},
		{"get_bank_transaction", map[string]string{"transaction_id": "0"}, "transaction_id must be a positive numeric ID"},
		{"get_bank_account", map[string]string{"account_id": "0"}, "account_id must be a positive numeric ID"},
		{"get_recurring_invoice", map[string]string{"recurring_invoice_id": "0"}, "recurring_invoice_id must be a positive numeric ID"},
		{"list_recurring_invoices", map[string]string{"contact_id": "abc"}, "contact_id must be a positive numeric ID"},
		{"list_recurring_invoices", map[string]string{"view": "paid"}, "invalid recurring invoice view"},
		{"get_task", map[string]string{"task_id": "0"}, "task_id must be a positive numeric ID"},
		{"list_tasks", map[string]string{"project_id": "abc"}, "invalid project ID"},
		{"list_timeslips", map[string]string{"from_date": "invalid"}, "from_date must be a valid date"},
		{"list_bank_transactions", map[string]string{"account_id": "42", "to_date": "invalid"}, "to_date must be a valid date"},
	} {
		t.Run(tc.tool+"/"+tc.want, func(t *testing.T) {
			testutil.CallToolError(t, session, tc.tool, tc.args, tc.want)
		})
	}
}

func TestReadToolsPropagateFreeAgentErrors(t *testing.T) {
	transport := testutil.RoundTripFunc(func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, testutil.NewClient(t, transport), Permissions{})
	})
	testutil.CallToolError(t, session, "get_recurring_invoice", map[string]string{"recurring_invoice_id": "42"}, "api error 403")
	for _, name := range []string{
		"get_balance_sheet_opening_balances", "get_trial_balance_opening_balances",
		"get_invoice_timeline", "get_invoice_default_additional_text", "list_recurring_invoices",
		"get_balance_sheet", "get_trial_balance_summary", "get_profit_and_loss",
		"get_company_information", "get_tax_timeline", "list_business_categories",
		"list_contacts", "list_users", "get_current_user",
		"list_projects", "list_tasks", "list_timeslips", "list_bank_accounts",
	} {
		t.Run(name, func(t *testing.T) {
			testutil.CallToolError(t, session, name, nil, "api error 403")
		})
	}
}
