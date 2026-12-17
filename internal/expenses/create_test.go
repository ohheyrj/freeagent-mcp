package expenses

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestCreateExpense(t *testing.T) {
	categoryURL := freeagent.BaseURL + "/categories/123"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.Method + " " + r.URL.String() {
		case "GET " + freeagent.BaseURL + "/categories":
			return testutil.JSONResponse(http.StatusOK, fmt.Sprintf(`{"admin_expenses_categories":[{"nominal_code":"001","url":%q}]}`, categoryURL)), nil
		case "POST " + freeagent.BaseURL + "/expenses":
			defer r.Body.Close()
			var body struct {
				Expense freeagent.CreateExpenseOptions `json:"expense"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				return nil, err
			}
			e := body.Expense
			if e.UserURL != freeagent.BaseURL+"/users/42" || e.ProjectURL != freeagent.BaseURL+"/projects/7" || e.Category != categoryURL ||
				e.GrossValue != "-25.00" || e.Currency != "GBP" || e.ReceiptReference != "R1" || e.Description != "Hosting" ||
				e.DatedOn != "2026-12-01" || e.Recurring != "Quarterly" || e.NextRecursOn != "2027-03-01" {
				t.Errorf("unexpected expense: %+v", e)
			}
			return testutil.JSONResponse(http.StatusCreated, `{"expense":{"description":"Hosting"}}`), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
	})
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}, &sync.Mutex{}, Options{ExpensesCreate: true})
	})
	output := testutil.CallToolOK(t, session, "create_expense", map[string]string{
		"user_id": "42", "project_id": "7", "category_code": "001", "dated_on": "2026-12-01",
		"description": "Hosting", "gross_value": "-25.00", "currency": "GBP", "receipt_reference": "R1",
		"recurring": "Quarterly", "next_recurs_on": "2027-03-01",
	})
	if expense, ok := output["expense"].(map[string]any); !ok || expense["description"] != "Hosting" {
		t.Fatalf("unexpected output: %#v", output)
	}
}

func TestCreateExpenseValidation(t *testing.T) {
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid expense reached FreeAgent: %s %s", r.Method, r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	session := testutil.NewSession(t, func(server *mcp.Server) {
		registerCreateExpense(server, &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}, &sync.Mutex{})
	})
	for _, tc := range []struct{ field, value, want string }{
		{"user_id", "0", "user_id must be"},
		{"project_id", "bad", "project_id must be"},
		{"dated_on", "2026-02-30", "dated_on must be"},
		{"gross_value", "£10", "gross_value must be"},
		{"category_code", " ", "must not be blank"},
		{"description", " ", "must not be blank"},
		{"recurring", "Daily", "unsupported recurring"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			args := map[string]string{"user_id": "42", "category_code": "001", "dated_on": "2026-12-01", "description": "Train", "gross_value": "-10.00"}
			args[tc.field] = tc.value
			testutil.CallToolError(t, session, "create_expense", args, tc.want)
		})
	}
}

func TestCreateExpenseWithReceipt(t *testing.T) {
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		switch r.Method + " " + r.URL.String() {
		case "GET " + freeagent.BaseURL + "/categories":
			return testutil.JSONResponse(http.StatusOK, `{"admin_expenses_categories":[{"nominal_code":"001","url":"/categories/123"}]}`), nil
		case "POST " + freeagent.BaseURL + "/expenses":
			defer r.Body.Close()
			var body struct {
				Expense freeagent.CreateExpenseOptions `json:"expense"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				return nil, err
			}
			e := body.Expense
			if e.Recurring != "" || e.ProjectURL != "" || e.Attachment == nil || string(e.Attachment.Data) != "receipt" || e.Attachment.FileName != "receipt.png" {
				t.Errorf("unexpected one-off expense: %+v", e)
			}
			return testutil.JSONResponse(http.StatusCreated, `{"expense":{"url":"/expenses/87"}}`), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
	})
	session := testutil.NewSession(t, func(server *mcp.Server) {
		registerCreateExpense(server, &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}, &sync.Mutex{})
	})
	args := map[string]any{"user_id": "42", "category_code": "001", "dated_on": "2026-12-01", "description": "Train", "gross_value": "-10.00",
		"attachment": map[string]string{"file_name": "receipt.png", "content_type": "image/png", "data": "cmVjZWlwdA=="},
	}
	output := testutil.CallToolOK(t, session, "create_expense", args)
	if expense, ok := output["expense"].(map[string]any); !ok || expense["url"] != "/expenses/87" {
		t.Errorf("unexpected response: %#v", output)
	}
	args["category_code"] = "999"
	testutil.CallToolError(t, session, "create_expense", args, "no category URL found")
	args["category_code"] = "001"
	receipt := args["attachment"].(map[string]string)
	receipt["content_type"] = "text/plain"
	testutil.CallToolError(t, session, "create_expense", args, "unsupported expense attachment content type")
	receipt["data"] = "!invalid"
	testutil.CallToolError(t, session, "create_expense", args, "attachment.data must be valid base64")
}

func TestApplyRecurrence(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   createExpenseInput
		wantErr string
	}{
		{"one-off", createExpenseInput{}, ""},
		{"frequency only", createExpenseInput{Recurring: "Weekly"}, ""},
		{"bounded", createExpenseInput{Recurring: "Two Monthly", NextRecursOn: "2027-02-01", RecurringEndDate: "2027-06-01"}, ""},
		{"missing frequency", createExpenseInput{NextRecursOn: "2027-01-01"}, "recurring is required"},
		{"unknown frequency", createExpenseInput{Recurring: "Daily"}, "unsupported recurring"},
		{"invalid next date", createExpenseInput{Recurring: "Weekly", NextRecursOn: "2027-02-29"}, "next_recurs_on"},
		{"invalid end date", createExpenseInput{Recurring: "Weekly", RecurringEndDate: "01/02/2027"}, "recurring_end_date"},
		{"reversed", createExpenseInput{Recurring: "Weekly", NextRecursOn: "2027-02-01", RecurringEndDate: "2027-01-01"}, "on or before"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var opts freeagent.CreateExpenseOptions
			err := tc.input.applyRecurrence(&opts)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if opts.Recurring != tc.input.Recurring || opts.NextRecursOn != tc.input.NextRecursOn || opts.RecurringEndDate != tc.input.RecurringEndDate {
				t.Errorf("unexpected schedule: %+v", opts.ExpenseFields)
			}
		})
	}
}
