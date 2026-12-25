package tools

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/testutil"
)

// Exercise the public server registration, including the resource-specific input schemas.
func TestDeleteTools(t *testing.T) {
	const files = "/bank_transaction_explanations/42/attachments"
	for _, tc := range []struct {
		name  string
		perms Permissions
		path  string
		args  map[string]string
	}{
		{"delete_attachment", Permissions{AttachmentsDelete: true}, "/attachments/42", map[string]string{"attachment_id": "42"}},
		{"delete_bank_transaction", Permissions{BankTransactionsDelete: true}, "/bank_transaction/42", map[string]string{"transaction_id": "42"}},
		{"delete_bank_transaction_explanation", Permissions{BankTransactionExplanationDelete: true}, "/bank_transaction_explanations/42", map[string]string{"explanation_id": "42"}},
		{"delete_bank_transaction_explanation_attachment", Permissions{BankTransactionExplanationAttachmentDelete: true}, files, map[string]string{"explanation_id": "42", "attachment_id": "73"}},
		{"delete_all_bank_transaction_explanation_attachments", Permissions{BankTransactionExplanationAttachmentDeleteAll: true}, files, map[string]string{"explanation_id": "42"}},
		{"delete_category", Permissions{CategoriesDelete: true}, "/categories/001-2", map[string]string{"nominal_code": "001-2"}},
		{"delete_contact", Permissions{ContactsDelete: true}, "/contacts/42", map[string]string{"contact_id": "42"}},
		{"delete_expense", Permissions{ExpensesDelete: true}, "/expenses/42", map[string]string{"expense_id": "42"}},
		{"delete_invoice", Permissions{InvoicesDelete: true}, "/invoices/42", map[string]string{"invoice_id": "42"}},
		{"delete_project", Permissions{ProjectsDelete: true}, "/projects/42", map[string]string{"project_id": "42"}},
		{"delete_task", Permissions{TasksDelete: true}, "/tasks/42", map[string]string{"task_id": "42"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := func(status int) *mcp.ClientSession {
				t.Helper()
				rt := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
					if status == 0 {
						t.Errorf("invalid input reached %s", r.URL)
						return nil, fmt.Errorf("unexpected request")
					}
					if r.URL.String() != freeagent.DefaultBaseURL+tc.path {
						return nil, fmt.Errorf("unexpected target %s", r.URL)
					}
					if tc.name == "delete_bank_transaction_explanation_attachment" {
						if r.Method != http.MethodPut {
							return nil, fmt.Errorf("single-file removal used %s instead of PUT", r.Method)
						}
						var payload map[string][]map[string]string
						if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
							return nil, err
						}
						want := map[string][]map[string]string{"attachments": {{"url": freeagent.DefaultBaseURL + "/attachments/73", "_destroy": "true"}}}
						if !reflect.DeepEqual(payload, want) {
							t.Errorf("unexpected removal payload: %v", payload)
						}
					} else if r.Method != http.MethodDelete || (r.Body != nil && r.Body != http.NoBody) {
						return nil, fmt.Errorf("expected DELETE without a payload, got %s %s", r.Method, r.URL)
					}
					if status == http.StatusForbidden {
						return testutil.JSONResponse(status, `{"error":"Forbidden"}`), nil
					}
					return testutil.JSONResponse(status, ""), nil
				})
				return testutil.NewSession(t, func(s *mcp.Server) { Register(s, testutil.NewClient(t, rt), tc.perms) })
			}
			out := testutil.CallToolOK(t, session(http.StatusNoContent), tc.name, tc.args)
			if out["deleted"] != true {
				t.Errorf("missing confirmation: %v", out)
			}
			for key, id := range tc.args {
				if out[key] != id {
					t.Errorf("wrong %s: %v", key, out)
				}
			}
			testutil.CallToolError(t, session(http.StatusForbidden), tc.name, tc.args, "api error 403")
			invalid := session(0)
			for key := range tc.args {
				args := maps.Clone(tc.args)
				args[key] = "0"
				want := key + " must be a positive numeric ID"
				if key == "nominal_code" {
					args[key] = "001/2"
					want = "invalid nominal code"
				}
				testutil.CallToolError(t, invalid, tc.name, args, want)
			}
			if tc.name == "delete_bank_transaction_explanation_attachment" {
				result, err := invalid.CallTool(t.Context(), &mcp.CallToolParams{Name: tc.name, Arguments: map[string]string{"explanation_id": "42"}})
				if err == nil && !result.IsError {
					t.Fatal("missing attachment_id was accepted")
				}
			}
		})
	}
}

func TestExcludedDeletes(t *testing.T) {
	t.Setenv("FA_USERS_DELETE", "true")
	t.Setenv("FA_BANK_ACCOUNTS_DELETE", "true")
	perms, err := LoadPermissions()
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range listToolsForTest(t, perms) {
		if tool.Name == "delete_user" || tool.Name == "delete_bank_account" {
			t.Errorf("unexpected administrative tool: %s", tool.Name)
		}
	}
}
