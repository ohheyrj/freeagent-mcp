package timeslips

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestUpdateTimeslipSendsOnlyHours(t *testing.T) {
	// Intercept the SDK request without opening a port or changing freeagent.BaseURL.
	wantURL := freeagent.BaseURL + "/timeslips/42"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPut || r.URL.String() != wantURL {
			t.Errorf("expected PUT %s, got %s %s", wantURL, r.Method, r.URL)
		}
		if r.Body == nil {
			return nil, fmt.Errorf("missing update request body")
		}
		defer r.Body.Close()

		var payload map[string]map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			return nil, fmt.Errorf("decode update request: %w", err)
		}
		fields := payload["timeslip"]
		if len(payload) != 1 || len(fields) != 1 || fields["hours"] != "2.5" {
			t.Errorf(`expected {"timeslip":{"hours":"2.5"}}, got %v`, payload)
		}

		return testutil.JSONResponse(http.StatusOK, `{"timeslip":{"url":"https://example.test/v2/timeslips/42","hours":"2.5"}}`), nil
	})

	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, &sync.Mutex{}, Options{Update: true})
	})

	output := testutil.CallToolOK(t, session, "update_timeslip",
		map[string]any{
			"timeslip_id": "42",
			"hours":       "2.5",
		})
	timeslip, ok := output["timeslip"].(map[string]any)
	if !ok || timeslip["url"] != "https://example.test/v2/timeslips/42" || timeslip["hours"] != "2.5" {
		t.Errorf("expected the saved timeslip with updated hours, got %v", output["timeslip"])
	}
}
