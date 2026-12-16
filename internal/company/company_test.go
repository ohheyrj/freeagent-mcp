package company

import (
	"encoding/json"
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestGetCompanyInformation(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/company", `{"company":{"id":12345,"name":"Example Ltd","currency":"GBP"}}`)
	output := testutil.CallToolOK(t, session, "get_company_information", nil)
	company, ok := output["company"].(map[string]any)
	if !ok || company["id"] != "12345" || company["name"] != "Example Ltd" || company["currency"] != "GBP" {
		t.Errorf("unexpected company: %#v", output)
	}
}

func TestListBusinessCategories(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/company/business_categories", `{"business_categories":["Consultancy","Retail"]}`)
	output := testutil.CallToolOK(t, session, "list_business_categories", nil)
	categories, ok := output["business_categories"].([]any)
	if !ok || len(categories) != 2 || categories[0] != "Consultancy" || categories[1] != "Retail" {
		t.Errorf("unexpected categories: %#v", output)
	}
}

func TestGetTaxTimeline(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/company/tax_timeline",
		`{"timeline_items":[{"dated_on":"2026-01-31","amount_due":125.75,"is_personal":true}]}`)
	output := testutil.CallToolOK(t, session, "get_tax_timeline", nil)
	item := testutil.SingleRow(t, output, "timeline_items")
	if item["dated_on"] != "2026-01-31" || item["amount_due"] != json.Number("125.75") || item["is_personal"] != true {
		t.Errorf("unexpected timeline item: %#v", item)
	}
}
