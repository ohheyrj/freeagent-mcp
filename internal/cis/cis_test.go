package cis

import (
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func testSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{})
	})
}

func TestReads(t *testing.T) {
	for _, tc := range []struct {
		tool       string
		args       map[string]any
		path, body string
		key, field string
		want       any
	}{
		{"list_cis_bands", nil, "/cis_bands", `{"available_bands":[{"name":"cis_standard","deduction_rate":"0.2"}]}`, "cis_bands", "deduction_rate", "0.2"},
		{"get_cis_settings", nil, "/cis_settings", `{"cis_settings":{"contractor_details":null,"subcontractor_details":{"cis_deduction_rates":["cis_standard"]}}}`, "cis_settings", "contractor_details", nil},
	} {
		t.Run(tc.tool+tc.path, func(t *testing.T) {
			session := testutil.NewGETSession(t, Register, tc.path, tc.body)
			out := testutil.CallToolOK(t, session, tc.tool, tc.args)
			row, ok := out[tc.key].(map[string]any)
			if !ok {
				row = testutil.SingleRow(t, out, tc.key)
			}
			if row[tc.field] != tc.want {
				t.Errorf("%s = %#v, want %#v", tc.field, row[tc.field], tc.want)
			}
		})
	}
}

func TestAPIErrors(t *testing.T) {
	session := testSession(t, func(*http.Request) (*http.Response, error) {
		return testutil.JSONResponse(http.StatusForbidden, `{}`), nil
	})
	testutil.CallToolError(t, session, "list_cis_bands", nil, "api error 403")
	testutil.CallToolError(t, session, "get_cis_settings", nil, "api error 403")
}

func TestGetCISSettingsReturnsSubcontractorDetails(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/cis_settings", `{"cis_settings":{"contractor_details":null,"subcontractor_details":{"cis_deduction_rates":["cis_standard"]}}}`)
	out := testutil.CallToolOK(t, session, "get_cis_settings", nil)
	settings, _ := out["cis_settings"].(map[string]any)
	details, _ := settings["subcontractor_details"].(map[string]any)
	if rates, _ := details["cis_deduction_rates"].([]any); len(rates) != 1 || rates[0] != "cis_standard" {
		t.Errorf("unexpected CIS settings: %#v", out)
	}
}
