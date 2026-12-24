package expenses

import (
	"net/url"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/ohheyrj/go-freeagent"
)

func TestListExpenses(t *testing.T) {
	const body = `{"expenses":[{"description":"Hosting"}]}`
	for _, tc := range []struct {
		name  string
		args  map[string]string
		query string
	}{
		{"defaults", map[string]string{}, "page=1&per_page=100"},
		{"end date only", map[string]string{"to_date": "2026-12-31"}, "page=1&per_page=100&to_date=2026-12-31"},
		{"all filters", map[string]string{
			"view": "recurring", "from_date": "2026-12-01", "to_date": "2026-12-31", "project_id": "7", "updated_since": "2026-12-01T09:00:00Z",
		}, "from_date=2026-12-01&page=1&per_page=100&project=" + url.QueryEscape(freeagent.DefaultBaseURL+"/projects/7") + "&to_date=2026-12-31&updated_since=2026-12-01T09%3A00%3A00Z&view=recurring"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := testutil.NewGETSession(t, registerListExpenses, "/expenses?"+tc.query, body)
			output := testutil.CallToolOK(t, session, "list_expenses", tc.args)
			if row := testutil.SingleRow(t, output, "expenses"); row["description"] != "Hosting" {
				t.Errorf("unexpected expense: %#v", row)
			}
		})
	}
}

func TestListExpensesInvalidFilters(t *testing.T) {
	session := testutil.NewGETSession(t, registerListExpenses, "/expenses", `{}`)
	for _, tc := range []struct {
		args map[string]string
		want string
	}{
		{map[string]string{"from_date": "2026-02-30"}, "from_date must be a valid date"},
		{map[string]string{"from_date": "2026-12-31", "to_date": "2026-12-01"}, "from_date must be on or before to_date"},
		{map[string]string{"project_id": "0"}, "project_id must be a positive numeric ID"},
		{map[string]string{"updated_since": "2026-12-01"}, "updated_since must be a valid"},
		{map[string]string{"view": "all"}, "invalid view"},
	} {
		testutil.CallToolError(t, session, "list_expenses", tc.args, tc.want)
	}
}
