package bills

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/testutil"
)

func writeSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		c := testutil.NewClient(t, rt)
		Register(s, c, &sync.Mutex{}, Options{Create: true, Update: true})
	})
}

func TestCreateBill(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	lookups := 0
	session := writeSession(t, func(r *http.Request) (*http.Response, error) {
		switch r.Method + " " + r.URL.String() {
		case "GET " + base + "/categories":
			lookups++
			return testutil.JSONResponse(200, `{"admin_expenses_categories":[{"nominal_code":"001","url":"/categories/56"}],"general_categories":[{"nominal_code":"002","url":"/categories/57"}]}`), nil
		case "POST " + base + "/bills":
			var payload struct {
				Bill struct {
					Contact, Reference, Project string
					Items                       []struct {
						Category string
						Rate     float64 `json:"sales_tax_rate"`
					} `json:"bill_items"`
					Attachment struct{ Data string }
				}
			}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				return nil, err
			}
			b := payload.Bill
			if b.Contact != base+"/contacts/7" || b.Project != base+"/projects/3" || b.Reference != "SUP-2" || b.Attachment.Data != "YWJj" || len(b.Items) != 2 || b.Items[0].Category != "/categories/56" || b.Items[0].Rate != 20 || b.Items[1].Category != "/categories/57" {
				return nil, fmt.Errorf("unexpected bill: %+v", b)
			}
			return testutil.JSONResponse(201, `{"bill":{"reference":"SUP-2","url":"/bills/42"}}`), nil
		}
		return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
	})
	out := testutil.CallToolOK(t, session, "create_bill", map[string]any{
		"contact_id": "7", "project_id": "3", "reference": "SUP-2", "dated_on": "2026-01-01", "due_on": "2026-01-31",
		"attachment": map[string]string{"data": "YWJj", "file_name": "bill.pdf", "content_type": "application/x-pdf"},
		"bill_items": []map[string]string{{"category_code": "001", "total_value": "12.00", "sales_tax_rate": "20"}, {"category_code": "002", "total_value_ex_tax": "-1.50"}},
	})
	bill, ok := out["bill"].(map[string]any)
	if !ok || bill["reference"] != "SUP-2" || lookups != 1 {
		t.Fatalf("unexpected result: %v, lookups: %d", out, lookups)
	}
}

func TestUpdateBill(t *testing.T) {
	const base = freeagent.DefaultBaseURL
	session := writeSession(t, func(r *http.Request) (*http.Response, error) {
		if r.Method == "GET" && r.URL.String() == base+"/categories" {
			return testutil.JSONResponse(200, `{"general_categories":[{"nominal_code":"001","url":"/categories/56"}]}`), nil
		}
		if r.Method != "PUT" || r.URL.String() != base+"/bills/42" {
			return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		got, _ := json.Marshal(body["bill"])
		want := `{"bill_items":[{"description":"New","url":"` + base + `/bill_items/1"},{"_destroy":1,"url":"` + base + `/bill_items/2"},{"category":"/categories/56","total_value":"42.00","url":""}],"comments":"","is_paid_by_hire_purchase":false}`
		if string(got) != want {
			return nil, fmt.Errorf("unexpected patch: %s", got)
		}
		return testutil.JSONResponse(200, `{}`), nil
	})
	out := testutil.CallToolOK(t, session, "update_bill", map[string]any{"bill_id": "42", "comments": "", "is_paid_by_hire_purchase": false, "bill_items": []map[string]any{{"bill_item_id": "1", "description": "New"}, {"bill_item_id": "2", "delete": true}, {"category_code": "001", "total_value": "42.00"}}})
	if out["updated"] != true || out["bill_id"] != "42" {
		t.Fatalf("unexpected result: %v", out)
	}
}

func TestInvalidBillWrites(t *testing.T) {
	session := writeSession(t, func(r *http.Request) (*http.Response, error) {
		t.Errorf("unexpected request %s", r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	testutil.CallToolError(t, session, "create_bill", map[string]any{"contact_id": "7", "dated_on": "2026-01-01", "due_on": "2026-01-31", "reference": "A", "bill_items": []any{}}, "between 1 and 40")
	for _, tc := range []struct {
		args map[string]any
		want string
	}{
		{map[string]any{"bill_id": "0"}, "bill_id must be a positive numeric ID"},
		{map[string]any{"bill_id": "42"}, "at least one bill field"},
		{map[string]any{"bill_id": "42", "attachment": map[string]string{"file_name": "a.pdf", "data": "!", "content_type": "application/x-pdf"}}, "valid base64"},
		{map[string]any{"bill_id": "42", "bill_items": []any{map[string]any{"delete": true}}}, "bill_item_id is required"},
		{map[string]any{"bill_id": "42", "bill_items": []any{map[string]any{"bill_item_id": "2", "delete": true, "description": "New"}}}, "cannot edit and delete"},
	} {
		testutil.CallToolError(t, session, "update_bill", tc.args, tc.want)
	}
}

func TestBillWriteErrors(t *testing.T) {
	session := writeSession(t, func(r *http.Request) (*http.Response, error) {
		if r.Method == http.MethodGet && r.URL.Path == "/v2/categories" {
			return testutil.JSONResponse(http.StatusOK, `{"general_categories":[{"nominal_code":"001","url":"/categories/56"}]}`), nil
		}
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
	})
	testutil.CallToolError(t, session, "update_bill", map[string]string{"bill_id": "42", "comments": "New"}, "api error 403")
	testutil.CallToolError(t, session, "create_bill", map[string]any{
		"contact_id": "7", "reference": "A", "dated_on": "2026-01-01", "due_on": "2026-01-31",
		"bill_items": []map[string]string{{"category_code": "001", "total_value": "42.00"}},
	}, "api error 403")
}
