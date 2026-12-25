package payroll

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"freeagent-mcp/internal/testutil"
)

func TestPayrollInvalidInputs(t *testing.T) {
	session := payrollSession(t, Options{Read: true, SetPaymentStatus: true}, func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid input reached FreeAgent: %s %s", r.Method, r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	for _, tc := range []struct {
		name, tool string
		args       map[string]any
		want       string
	}{
		{"short year", "list_payroll", map[string]any{"year": 26}, "four-digit year"},
		{"long year", "get_payroll", map[string]any{"year": 10000, "period": 0}, "four-digit year"},
		{"negative period", "get_payroll", map[string]any{"year": 2026, "period": -1}, "between 0 and 11"},
		{"period twelve", "get_payroll", map[string]any{"year": 2026, "period": 12}, "between 0 and 11"},
		{"invalid write year", "set_payroll_payment_status", map[string]any{"year": 0, "payment_date": "2025-05-22", "status": "mark_as_paid"}, "four-digit year"},
		{"invalid date", "set_payroll_payment_status", map[string]any{"year": 2026, "payment_date": "2026-02-29", "status": "mark_as_paid"}, "invalid payment date"},
		{"invalid action", "set_payroll_payment_status", map[string]any{"year": 2026, "payment_date": "2025-05-22", "status": "paid"}, "invalid payment status"},
	} {
		t.Run(tc.name, func(t *testing.T) { testutil.CallToolError(t, session, tc.tool, tc.args, tc.want) })
	}
	// The schema must reject an omitted period rather than interpreting it as period zero.
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: "get_payroll", Arguments: map[string]int{"year": 2026}})
	if err == nil && !result.IsError {
		t.Fatal("get_payroll accepted a missing period")
	}
}
