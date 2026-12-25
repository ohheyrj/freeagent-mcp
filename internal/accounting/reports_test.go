package accounting

import (
	"encoding/json"
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestGetBalanceSheet(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		args        map[string]string
	}{
		{"default", "", nil},
		{"dated", "?as_at_date=2024-02-29", map[string]string{"as_at_date": "2024-02-29"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := testutil.NewGETSession(t, Register, "/accounting/balance_sheet"+tc.query,
				`{"balance_sheet":{"currency":"GBP","total_assets":1234.56}}`)
			output := testutil.CallToolOK(t, session, "get_balance_sheet", tc.args)
			sheet, ok := output["balance_sheet"].(map[string]any)
			if !ok || sheet["currency"] != "GBP" || sheet["total_assets"] != json.Number("1234.56") {
				t.Errorf("unexpected balance sheet: %#v", output)
			}
		})
	}
}

func TestGetProfitAndLoss(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/accounting/profit_and_loss/summary",
		`{"profit_and_loss_summary":{"income":"200.00","operating_profit":"-12.50"}}`)
	output := testutil.CallToolOK(t, session, "get_profit_and_loss", nil)
	summary, ok := output["profit_and_loss_summary"].(map[string]any)
	if !ok || summary["income"] != "200.00" || summary["operating_profit"] != "-12.50" {
		t.Errorf("unexpected profit and loss: %#v", output)
	}
}

func TestGetTrialBalanceSummary(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		args        map[string]string
	}{
		{"default", "?page=1&per_page=100", nil},
		{"end only", "?page=1&per_page=100&to_date=2025-03-31", map[string]string{"to_date": "2025-03-31"}},
		{"range", "?from_date=2025-03-01&page=1&per_page=100&to_date=2025-03-31", map[string]string{"from_date": "2025-03-01", "to_date": "2025-03-31"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := testutil.NewGETSession(t, Register, "/accounting/trial_balance/summary"+tc.query,
				`{"trial_balance_summary":[{"nominal_code":"001","total":"-42.50"}]}`)
			output := testutil.CallToolOK(t, session, "get_trial_balance_summary", tc.args)
			row := testutil.SingleRow(t, output, "trial_balance_summary")
			if row["nominal_code"] != "001" || row["total"] != "-42.50" {
				t.Errorf("unexpected trial balance: %#v", row)
			}
		})
	}
}

func TestGetBalanceSheetOpeningBalances(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/accounting/balance_sheet/opening_balances", `{"balance_sheet":{"currency":"GBP","total_assets":123.45}}`)
	output := testutil.CallToolOK(t, session, "get_balance_sheet_opening_balances", nil)
	sheet, ok := output["balance_sheet"].(map[string]any)
	if !ok || sheet["total_assets"] != json.Number("123.45") {
		t.Errorf("unexpected opening balance sheet: %#v", output)
	}
}

func TestGetTrialBalanceOpeningBalances(t *testing.T) {
	session := testutil.NewGETSession(t, Register, "/accounting/trial_balance/summary/opening_balances?page=1&per_page=100", `{"trial_balance_summary":[{"nominal_code":"001","total":"-42.50"}]}`)
	output := testutil.CallToolOK(t, session, "get_trial_balance_opening_balances", nil)
	row := testutil.SingleRow(t, output, "trial_balance_summary")
	if row["nominal_code"] != "001" || row["total"] != "-42.50" {
		t.Errorf("unexpected opening trial balance: %#v", row)
	}
}
