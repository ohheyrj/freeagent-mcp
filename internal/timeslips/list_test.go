package timeslips

import (
	"net/url"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/ohheyrj/go-freeagent"
)

func TestListTimeslips(t *testing.T) {
	project := url.QueryEscape(freeagent.DefaultBaseURL + "/projects/42")
	path := "/timeslips?from_date=2025-03-01&page=1&per_page=100&project=" + project + "&to_date=2025-03-31"
	session := testutil.NewGETSession(t, registerTimeslipTools, path, `{"timeslips":[{"hours":"1.50","dated_on":"2025-03-05"}]}`)
	output := testutil.CallToolOK(t, session, "list_timeslips", map[string]string{
		"from_date": "2025-03-01", "to_date": "2025-03-31", "project_id": "42",
	})
	row := testutil.SingleRow(t, output, "timeslips")
	if row["hours"] != "1.50" || row["dated_on"] != "2025-03-05" {
		t.Errorf("unexpected timeslip: %#v", row)
	}
}
