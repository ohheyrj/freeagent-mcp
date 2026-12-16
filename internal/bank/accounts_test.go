package bank

import (
	"maps"
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestListBankAccountsReturnsSummaries(t *testing.T) {
	session := testutil.NewGETSession(t, registerBankAccountTools, "/bank_accounts?page=1&per_page=100",
		`{"bank_accounts":[{"url":"https://api.freeagent.com/v2/bank_accounts/42","name":"Current","currency":"GBP","current_balance":"123.45","account_number":"12345678","sort_code":"123456"}]}`)
	output := testutil.CallToolOK(t, session, "list_bank_accounts", nil)
	account := testutil.SingleRow(t, output, "accounts")
	want := map[string]any{"id": "42", "name": "Current", "currency": "GBP", "current_balance": "123.45"}
	if !maps.Equal(account, want) {
		t.Errorf("account summary = %#v, want %#v", account, want)
	}
}
