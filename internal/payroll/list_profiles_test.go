package payroll

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestListPayrollProfiles(t *testing.T) {
	for _, tc := range []struct {
		args map[string]any
		path string
	}{
		{map[string]any{"year": 2026}, "/payroll_profiles/2026?page=1&per_page=100"},
		{map[string]any{"year": 2026, "user_id": "42"}, "/payroll_profiles/2026?page=1&per_page=100&user=https%3A%2F%2Fapi.freeagent.com%2Fv2%2Fusers%2F42"},
	} {
		session := testutil.NewGETSession(t, registerReads, tc.path, `{"profiles":[{"date_of_birth":"1990-01-02","total_pay_in_previous_employment":"123.45"}]}`)
		row := testutil.SingleRow(t, testutil.CallToolOK(t, session, "list_payroll_profiles", tc.args), "payroll_profiles")
		if row["date_of_birth"] != "1990-01-02" || row["total_pay_in_previous_employment"] != json.Number("123.45") {
			t.Error("unexpected payroll profile")
		}
	}
}

func TestListPayrollProfilesErrors(t *testing.T) {
	requests := 0
	session := payrollSession(t, Options{Read: true}, func(*http.Request) (*http.Response, error) {
		requests++
		return testutil.JSONResponse(http.StatusForbidden, `{}`), nil
	})
	testutil.CallToolError(t, session, "list_payroll_profiles", map[string]any{"year": 26}, "four-digit year")
	testutil.CallToolError(t, session, "list_payroll_profiles", map[string]any{"year": 2026, "user_id": "0"}, "user_id must be a positive numeric ID")
	if requests != 0 {
		t.Errorf("invalid input sent %d requests", requests)
	}
	testutil.CallToolError(t, session, "list_payroll_profiles", map[string]any{"year": 2026}, "api error 403")
}

func TestListPayrollProfilesRequiresRead(t *testing.T) {
	session := payrollSession(t, Options{SetPaymentStatus: true}, nil)
	tools, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools.Tools {
		if strings.HasPrefix(tool.Name, "list_") || strings.HasPrefix(tool.Name, "get_") {
			t.Errorf("%s registered without the read option", tool.Name)
		}
	}
}
