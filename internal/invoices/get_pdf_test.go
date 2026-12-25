package invoices

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestGetInvoicePDF(t *testing.T) {
	pdf := []byte("%PDF-1.7\n%\xff\x00\n%%EOF")
	body := fmt.Sprintf(`{"pdf":{"content":%q}}`, base64.StdEncoding.EncodeToString(pdf))
	session := testutil.NewGETSession(t, registerReads, "/invoices/73/pdf", body)
	got := testutil.CallToolResource(t, session, "get_invoice_pdf", map[string]string{"invoice_id": "73"})
	if got.URI != "freeagent://invoices/73/pdf" || got.MIMEType != "application/pdf" || !bytes.Equal(got.Blob, pdf) {
		t.Fatalf("unexpected invoice PDF: %#v", got)
	}
}

func TestGetInvoicePDFErrors(t *testing.T) {
	const name = "get_invoice_pdf"
	session := testutil.NewGETSession(t, registerReads, "/invoices/73/pdf", `{"pdf":{"content":""}}`)
	testutil.CallToolError(t, session, name, map[string]string{"invoice_id": "INV-073"}, "invoice_id must be a positive numeric ID")
	testutil.CallToolError(t, session, name, map[string]string{"invoice_id": "73"}, "no PDF content available")
}
