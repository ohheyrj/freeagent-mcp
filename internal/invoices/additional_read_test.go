package invoices

import (
	"net/url"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/ohheyrj/go-freeagent"
)

func TestGetInvoiceTimeline(t *testing.T) {
	session := testutil.NewGETSession(t, registerReads, "/invoices/timeline", `{"invoice_timeline_items":[{"reference":"INV-42","amount":"19.50"}]}`)
	output := testutil.CallToolOK(t, session, "get_invoice_timeline", nil)
	row := testutil.SingleRow(t, output, "timeline_items")
	if row["reference"] != "INV-42" || row["amount"] != "19.50" {
		t.Errorf("unexpected timeline item: %#v", row)
	}
}

func TestGetInvoiceDefaultAdditionalText(t *testing.T) {
	session := testutil.NewGETSession(t, registerReads, "/invoices/default_additional_text", `{"default_additional_text":"Thank you"}`)
	output := testutil.CallToolOK(t, session, "get_invoice_default_additional_text", nil)
	if output["default_additional_text"] != "Thank you" {
		t.Errorf("unexpected text: %#v", output)
	}
}

func TestListRecurringInvoices(t *testing.T) {
	for _, tc := range []struct {
		name, query string
		args        map[string]string
	}{
		{"default", "page=1&per_page=100", nil},
		{"filtered", "contact=" + url.QueryEscape(freeagent.DefaultBaseURL+"/contacts/42") + "&page=1&per_page=100&view=active", map[string]string{"view": "active", "contact_id": "42"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := testutil.NewGETSession(t, registerReads, "/recurring_invoices?"+tc.query, `{"recurring_invoices":[{"recurring_status":"active"}]}`)
			output := testutil.CallToolOK(t, session, "list_recurring_invoices", tc.args)
			row := testutil.SingleRow(t, output, "recurring_invoices")
			if row["recurring_status"] != "active" {
				t.Errorf("unexpected recurring invoice: %#v", row)
			}
		})
	}
}

func TestGetRecurringInvoice(t *testing.T) {
	session := testutil.NewGETSession(t, registerReads, "/recurring_invoices/73", `{"recurring_invoice":{"frequency":"Monthly"}}`)
	output := testutil.CallToolOK(t, session, "get_recurring_invoice", map[string]string{"recurring_invoice_id": "73"})
	invoice, ok := output["recurring_invoice"].(map[string]any)
	if !ok || invoice["frequency"] != "Monthly" {
		t.Errorf("unexpected recurring invoice: %#v", output)
	}
}
