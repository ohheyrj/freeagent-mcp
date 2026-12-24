package timeslips

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func TestDeleteTimeslipsCallsFreeAgent(t *testing.T) {
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		wantURL := freeagent.DefaultBaseURL + "/timeslips/9999"
		if r.Method != http.MethodDelete || r.URL.String() != wantURL {
			t.Errorf("expected DELETE %s, got %s %s", wantURL, r.Method, r.URL)
		}
		if r.Body != nil && r.Body != http.NoBody {
			t.Error("expected DELETE request to have no body")
		}
		w := httptest.NewRecorder()
		w.WriteHeader(http.StatusNoContent)
		return w.Result(), nil
	})

	faClient := testutil.NewClient(t, transport)
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, &sync.Mutex{}, Options{Delete: true})
	})

	output := testutil.CallToolOK(t, session, "delete_timeslip", map[string]any{"timeslip_id": "9999"})
	if output["deleted"] != true || output["timeslip_id"] != "9999" {
		t.Fatalf("expected confrmation that timeslip 9999 was deleted, got %v", output)
	}
}
