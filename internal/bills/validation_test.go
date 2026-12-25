package bills

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/testutil"
)

func TestBillWriteValidationBeforeRequest(t *testing.T) {
	session := writeSession(t, func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid write reached FreeAgent: %s %s", r.Method, r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	for _, tc := range []struct{ field, value, want string }{
		{"contact_id", "0", "contact_id must be a positive numeric ID"},
		{"project_id", "-1", "project_id must be a positive numeric ID"},
		{"property_id", "abc", "property_id must be a positive numeric ID"},
		{"exchange_rate", "1,20", "exchange_rate must be a decimal string"},
		{"rebill_factor", "NaN", "rebill_factor must be a decimal string"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			create := map[string]any{"contact_id": "7", "reference": "SUP-1", "dated_on": "2026-01-01", "due_on": "2026-01-31", "bill_items": []map[string]string{{"category_code": "001", "total_value": "42.00"}}}
			create[tc.field] = tc.value
			testutil.CallToolError(t, session, "create_bill", create, tc.want)
			testutil.CallToolError(t, session, "update_bill", map[string]string{"bill_id": "42", tc.field: tc.value}, tc.want)
		})
	}
	testutil.CallToolError(t, session, "create_bill", map[string]any{
		"contact_id": "7", "reference": "SUP-1", "dated_on": "2026-01-01", "due_on": "2026-01-31",
		"bill_items": []map[string]string{{"category_code": "001", "total_value": "42.00"}, {"category_code": "001"}},
	}, "bill item 2: total_value or total_value_ex_tax is required")
	for _, tc := range []struct {
		line map[string]string
		want string
	}{
		{map[string]string{"bill_item_id": "0"}, "bill_item_id must be"},
		{map[string]string{"total_value": "12.00", "category_code": " "}, "category_code is required"},
		{map[string]string{"bill_item_id": "3", "total_value": "£10"}, "total_value must be a decimal"},
		{map[string]string{"bill_item_id": "3", "project_id": "0"}, "project_id must be"},
		{map[string]string{"bill_item_id": "3", "stock_item_id": "0"}, "stock_item_id must be"},
		{map[string]string{"bill_item_id": "3", "sales_tax_rate": "20%"}, "sales_tax_rate must be a decimal"},
		{map[string]string{"bill_item_id": "3", "second_sales_tax_rate": "invalid"}, "second_sales_tax_rate must be a decimal"},
	} {
		testutil.CallToolError(t, session, "update_bill", map[string]any{"bill_id": "42", "bill_items": []map[string]string{tc.line}}, "bill item 1: "+tc.want)
	}
	lines := make([]map[string]string, 41)
	for i := range lines {
		lines[i] = map[string]string{"category_code": "001", "total_value": "1.00"}
	}
	testutil.CallToolError(t, session, "update_bill", map[string]any{"bill_id": "42", "bill_items": lines}, "at most 40 bill items")
}

func TestOversizedBillAttachment(t *testing.T) {
	fields := billFields{Attachment: &attachmentInput{Data: strings.Repeat("A", base64.StdEncoding.EncodedLen(5_000_000)+4)}}
	if _, err := fields.options(nil); err == nil || !strings.Contains(err.Error(), "5 MB limit") {
		t.Fatalf("expected attachment size error, got %v", err)
	}
}

func TestBillCategoryFailuresPreventWrites(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		body, want string
	}{
		{"forbidden", http.StatusForbidden, `{"error":"Forbidden"}`, "list categories: "},
		{"unknown", http.StatusOK, `{"general_categories":[{"nominal_code":"002","url":"/categories/56"}]}`, "no category URL found for nominal code"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := writeSession(t, func(r *http.Request) (*http.Response, error) {
				if r.Method != http.MethodGet || r.URL.String() != freeagent.DefaultBaseURL+"/categories" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				return testutil.JSONResponse(tc.status, tc.body), nil
			})
			lines := []map[string]string{{"category_code": "001", "total_value": "12.00"}}
			testutil.CallToolError(t, session, "create_bill", map[string]any{"contact_id": "7", "reference": "A", "dated_on": "2026-01-01", "due_on": "2026-01-31", "bill_items": lines}, tc.want)
			testutil.CallToolError(t, session, "update_bill", map[string]any{"bill_id": "42", "bill_items": lines}, tc.want)
		})
	}
}

func TestChangeBillSupplierOnly(t *testing.T) {
	session := writeSession(t, func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPut || r.URL.String() != freeagent.DefaultBaseURL+"/bills/42" {
			return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		var payload struct {
			Bill map[string]any `json:"bill"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			return nil, err
		}
		if len(payload.Bill) != 1 || payload.Bill["contact"] != freeagent.DefaultBaseURL+"/contacts/9" {
			t.Errorf("expected only supplier change, got %v", payload.Bill)
		}
		return testutil.JSONResponse(http.StatusOK, `{}`), nil
	})
	testutil.CallToolOK(t, session, "update_bill", map[string]string{"bill_id": "42", "contact_id": "9"})
}
