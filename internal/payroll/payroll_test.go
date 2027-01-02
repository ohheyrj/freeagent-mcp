package payroll

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func payrollSession(t *testing.T, opts Options, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, opts)
	})
}

func registerReads(s *mcp.Server, c *freeagent.Client, mu *sync.Mutex) {
	Register(s, c, mu, Options{Read: true})
}

func TestListPayroll(t *testing.T) {
	session := testutil.NewGETSession(t, registerReads, "/payroll/2026", `{"periods":[{"period":0,"dated_on":"2025-04-30"}],"payments":[{"due_on":"2025-05-22","amount_due":"123.45"}]}`)
	out := testutil.CallToolOK(t, session, "list_payroll", map[string]int{"year": 2026})
	year, ok := out["payroll"].(map[string]any)
	if !ok {
		t.Fatal("missing payroll object")
	}
	if period := testutil.SingleRow(t, year, "periods"); period["dated_on"] != "2025-04-30" {
		t.Error("unexpected pay date")
	}
	if payment := testutil.SingleRow(t, year, "payments"); payment["amount_due"] != json.Number("123.45") || payment["due_on"] != "2025-05-22" {
		t.Error("unexpected payment")
	}
}

func TestGetPayroll(t *testing.T) {
	for _, period := range []int{0, 11} {
		t.Run(fmt.Sprint(period), func(t *testing.T) {
			session := testutil.NewGETSession(t, registerReads, fmt.Sprintf("/payroll/2026/%d", period), fmt.Sprintf(`{"period":{"period":%d,"payslips":[{"basic_pay":"321.00","tax_code":"TEST"}]}}`, period))
			out := testutil.CallToolOK(t, session, "get_payroll", map[string]int{"year": 2026, "period": period})
			row, ok := out["period"].(map[string]any)
			if !ok || row["period"] != json.Number(fmt.Sprint(period)) {
				t.Fatal("wrong payroll period")
			}
			if slip := testutil.SingleRow(t, row, "payslips"); slip["basic_pay"] != "321.00" || slip["tax_code"] != "TEST" {
				t.Error("unexpected payslip")
			}
		})
	}
}

func TestSetPayrollPaymentStatusConfirmationOnly(t *testing.T) {
	for _, tc := range []struct{ input, action, method string }{
		{"MARK_AS_PAID", "mark_as_paid", http.MethodPut},
		{"mark_as_unpaid", "mark_as_unpaid", http.MethodGet},
	} {
		t.Run(tc.action, func(t *testing.T) {
			session := payrollSession(t, Options{SetPaymentStatus: true}, func(r *http.Request) (*http.Response, error) {
				want := freeagent.DefaultBaseURL + "/payroll/2026/payments/2025-05-22/" + tc.action
				if r.Method != tc.method || r.URL.String() != want {
					return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				return testutil.JSONResponse(http.StatusOK, `{"periods":[{"payslips":[{"basic_pay":"9876.54","tax_code":"PRIVATE"}]}],"payments":[{"amount_due":"123.45"}]}`), nil
			})
			result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "set_payroll_payment_status", Arguments: map[string]any{"year": 2026, "payment_date": "2025-05-22", "status": tc.input}})
			if err != nil {
				t.Fatal(err)
			}
			if result.IsError || len(result.Content) != 1 {
				t.Fatal("expected one success confirmation")
			}
			text, ok := result.Content[0].(*mcp.TextContent)
			if !ok {
				t.Fatal("expected text confirmation")
			}
			want := map[string]any{"updated": true, "year": float64(2026), "payment_date": "2025-05-22", "action": tc.action}
			structured, err := json.Marshal(result.StructuredContent)
			if err != nil {
				t.Fatal(err)
			}
			for name, data := range map[string][]byte{"structured": structured, "text": []byte(text.Text)} {
				var got map[string]any
				if err := json.Unmarshal(data, &got); err != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("%s response must contain only the payment confirmation", name)
				}
			}
		})
	}
}

func TestPayrollAPIErrors(t *testing.T) {
	session := payrollSession(t, Options{Read: true, SetPaymentStatus: true}, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{"error":"PRIVATE payroll details"}`), nil
	})
	testutil.CallToolError(t, session, "list_payroll", map[string]int{"year": 2026}, "api error 403")
	testutil.CallToolError(t, session, "get_payroll", map[string]int{"year": 2026, "period": 0}, "api error 403")
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "set_payroll_payment_status", Arguments: map[string]any{"year": 2026, "payment_date": "2025-05-22", "status": "mark_as_paid"}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsError || !strings.Contains(string(data), "api error 403") || strings.Contains(string(data), "PRIVATE") {
		t.Fatal("expected a 403 without the upstream response body")
	}
}
