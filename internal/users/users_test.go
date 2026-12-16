package users

import (
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestGetCurrentUser(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/users/me", `{"user":{"first_name":"Ada","url":"https://api.freeagent.com/v2/users/42"}}`)
	output := testutil.CallToolOK(t, session, "get_current_user", nil)
	user, ok := output["user"].(map[string]any)
	if !ok || user["first_name"] != "Ada" || user["url"] != "https://api.freeagent.com/v2/users/42" {
		t.Errorf("unexpected current user: %#v", output)
	}
}

func TestListUsers(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/users?page=1&per_page=100", `{"users":[{"first_name":"Grace","last_name":"Hopper"}]}`)
	output := testutil.CallToolOK(t, session, "list_users", nil)
	user := testutil.SingleRow(t, output, "users")
	if user["first_name"] != "Grace" || user["last_name"] != "Hopper" {
		t.Errorf("unexpected user: %#v", user)
	}
}
