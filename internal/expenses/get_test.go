package expenses

import (
	"encoding/json"
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestGetExpenseInvalidResponse(t *testing.T) {
	session := testutil.NewGETSession(t, registerGetExpense, "/expenses/42", `{`)
	testutil.CallToolError(t, session, "get_expense", map[string]string{"expense_id": "42"}, "get expense")
}

func TestGetExpense(t *testing.T) {
	session := testutil.NewGETSession(t, registerGetExpense, "/expenses/42", `{"expense":{"description":"Train","gross_value":-25.50,"attachment":{"file_name":"ticket.pdf"}}}`)
	output := testutil.CallToolOK(t, session, "get_expense", map[string]string{"expense_id": "42"})
	expense, ok := output["expense"].(map[string]any)
	if !ok || expense["description"] != "Train" || expense["gross_value"] != json.Number("-25.50") {
		t.Fatalf("unexpected expense: %#v", output)
	}
	attachment, ok := expense["attachment"].(map[string]any)
	if !ok || attachment["file_name"] != "ticket.pdf" {
		t.Errorf("unexpected attachment: %#v", expense["attachment"])
	}
	testutil.CallToolError(t, session, "get_expense", map[string]string{"expense_id": "0"}, "expense_id must be a positive numeric ID")
}
