package contacts

import (
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestListContacts(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		args        map[string]string
	}{
		{"default", "", nil},
		{"suppliers", "&view=suppliers", map[string]string{"view": "suppliers"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := testutil.NewGETSession(t, registerReads, "/contacts?page=1&per_page=100"+tc.query,
				`{"contacts":[{"organisation_name":"Example Ltd"}]}`)
			output := testutil.CallToolOK(t, session, "list_contacts", tc.args)
			contact := testutil.SingleRow(t, output, "contacts")
			if contact["organisation_name"] != "Example Ltd" {
				t.Errorf("unexpected contact: %#v", contact)
			}
		})
	}
}
