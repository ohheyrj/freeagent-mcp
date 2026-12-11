package tools

import (
	"fmt"
	"net/http"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestGetProject(t *testing.T) {
	const projectName = "Website redesign"
	wantURL := freeagent.BaseURL + "/projects/42"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != wantURL {
			return nil, fmt.Errorf("expected GET %s, got %s %s", wantURL, r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusOK,
			fmt.Sprintf(`{"project":{"name":%q}}`, projectName)), nil
	})

	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, Permissions{})
	})

	output := testutil.CallToolOK(t, session, "get_project", map[string]any{"project_id": "42"})
	project, ok := output["project"].(map[string]any)
	if !ok {
		t.Fatalf("expected project object, got %T", output["project"])
	}
	if got := project["name"]; got != projectName {
		t.Errorf("project.name = %v, want %q", got, projectName)
	}
}
