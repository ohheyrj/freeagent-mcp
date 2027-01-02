package emailaddresses

import (
	"net/http"
	"reflect"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestListEmailAddresses(t *testing.T) {
	for _, tc := range []struct {
		body string
		want []any
	}{
		{`{"email_addresses":["Accounts <accounts@example.com>"]}`, []any{"Accounts <accounts@example.com>"}},
		{`{"email_addresses":[]}`, []any{}},
	} {
		session := testutil.NewGETSession(t, Register, "/email_addresses", tc.body)
		out := testutil.CallToolOK(t, session, "list_email_addresses", nil)
		if !reflect.DeepEqual(out["email_addresses"], tc.want) {
			t.Errorf("email_addresses = %#v, want %#v", out["email_addresses"], tc.want)
		}
	}
}

func TestAPIErrors(t *testing.T) {
	session := testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, testutil.RoundTripFunc(func(*http.Request) (*http.Response, error) {
			return testutil.JSONResponse(http.StatusForbidden, `{}`), nil
		})), &sync.Mutex{})
	})
	testutil.CallToolError(t, session, "list_email_addresses", nil, "api error 403")
}
