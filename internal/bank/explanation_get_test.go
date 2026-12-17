package bank

import (
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestGetBankTransactionExplanation(t *testing.T) {
	session := testutil.NewGETSession(t, registerGetBankTransactionExplanation, "/bank_transaction_explanations/73",
		`{"bank_transaction_explanation":{"description":"Hosting","gross_value":"-42.50","bank_transaction":"/bank_transactions/99"}}`)
	output := testutil.CallToolOK(t, session, "get_bank_transaction_explanation", map[string]string{"explanation_id": "73"})
	explanation, ok := output["bank_transaction_explanation"].(map[string]any)
	if !ok || explanation["description"] != "Hosting" || explanation["gross_value"] != "-42.50" || explanation["bank_transaction"] != "/bank_transactions/99" {
		t.Fatalf("unexpected explanation: %#v", output)
	}
}
