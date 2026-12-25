package projects

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func TestGetProject(t *testing.T) {
	const projectName = "Website redesign"
	wantURL := freeagent.DefaultBaseURL + "/projects/42"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != wantURL {
			return nil, fmt.Errorf("expected GET %s, got %s %s", wantURL, r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusOK,
			fmt.Sprintf(`{"project":{"name":%q}}`, projectName)), nil
	})

	faClient := testutil.NewClient(t, transport)
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, &sync.Mutex{}, Options{})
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

func TestListProjects(t *testing.T) {
	session := testutil.NewGETSession(t, registerListProjects, "/projects?page=1&per_page=100&view=completed",
		`{"projects":[{"name":"Website","status":"Completed"}]}`)
	output := testutil.CallToolOK(t, session, "list_projects", map[string]string{"view": "completed"})
	project := testutil.SingleRow(t, output, "projects")
	if project["name"] != "Website" || project["status"] != "Completed" {
		t.Errorf("unexpected project: %#v", project)
	}
}
