package timeslips

import (
	"fmt"
	"io"
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

func timerSession(t *testing.T, opts Options, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, testutil.NewClient(t, rt), &sync.Mutex{}, opts)
	})
}

func TestTimeslipTimers(t *testing.T) {
	const wantURL = freeagent.DefaultBaseURL + "/timeslips/42/timer"
	for tool, method := range map[string]string{
		"start_timeslip_timer": http.MethodPost,
		"stop_timeslip_timer":  http.MethodDelete,
	} {
		t.Run(tool, func(t *testing.T) {
			calls := 0
			session := timerSession(t, Options{Timer: true}, func(r *http.Request) (*http.Response, error) {
				calls++
				if r.Method != method || r.URL.String() != wantURL {
					t.Errorf("expected %s %s, got %s %s", method, wantURL, r.Method, r.URL)
				}
				if r.Body != nil {
					if body, err := io.ReadAll(r.Body); err != nil || len(body) != 0 {
						t.Errorf("expected no request body, got %q, %v", body, err)
					}
				}
				return testutil.JSONResponse(http.StatusOK, `{"timeslip":{"url":"/timeslips/42","hours":"1.5"}}`), nil
			})
			out := testutil.CallToolOK(t, session, tool, map[string]string{"timeslip_id": "42"})
			timeslip, ok := out["timeslip"].(map[string]any)
			if !ok || timeslip["url"] != "/timeslips/42" || timeslip["hours"] != "1.5" || calls != 1 {
				t.Errorf("unexpected result after %d requests: %v", calls, out)
			}

			invalid := timerSession(t, Options{Timer: true}, func(r *http.Request) (*http.Response, error) {
				t.Errorf("unexpected request %s %s", r.Method, r.URL)
				return nil, fmt.Errorf("unexpected request")
			})
			testutil.CallToolError(t, invalid, tool, map[string]string{"timeslip_id": "42/timer"}, "timeslip_id must be a positive numeric ID")

			forbidden := timerSession(t, Options{Timer: true}, func(*http.Request) (*http.Response, error) {
				return testutil.JSONResponse(http.StatusForbidden, `{"error":"Forbidden"}`), nil
			})
			testutil.CallToolError(t, forbidden, tool, map[string]string{"timeslip_id": "42"}, "api error 403")
		})
	}
}

func TestTimersAreOptIn(t *testing.T) {
	for _, tc := range []struct {
		opts Options
		want int
	}{
		{Options{Create: true, Update: true, Delete: true}, 0},
		{Options{Timer: true}, 2},
	} {
		result, err := timerSession(t, tc.opts, nil).ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		for _, tool := range result.Tools {
			if tool.Name == "start_timeslip_timer" || tool.Name == "stop_timeslip_timer" {
				got++
				if tool.Annotations.ReadOnlyHint || !*tool.Annotations.DestructiveHint {
					t.Errorf("%s: unexpected annotations %+v", tool.Name, tool.Annotations)
				}
			}
		}
		if got != tc.want {
			t.Errorf("%+v: registered %d timer tools, want %d", tc.opts, got, tc.want)
		}
	}
}
