package attachment

import (
	"encoding/json"
	"testing"

	"freeagent-mcp/internal/testutil"
)

func TestGetAttachment(t *testing.T) {
	session := testutil.NewGETSession(t, registerReads, "/attachments/42", `{"attachment":{
		"file_name":"receipt.pdf","file_size":123,"content_type":"application/pdf",
		"content_src":"https://files.example/receipt","expires_at":"2026-12-17T10:00:00Z"}}`)
	output := testutil.CallToolOK(t, session, "get_attachment", map[string]string{"attachment_id": "42"})
	got, ok := output["attachment"].(map[string]any)
	if !ok || got["file_name"] != "receipt.pdf" || got["file_size"] != json.Number("123") || got["content_type"] != "application/pdf" ||
		got["content_src"] != "https://files.example/receipt" || got["expires_at"] != "2026-12-17T10:00:00Z" {
		t.Fatalf("unexpected attachment metadata: %#v", output)
	}
}

func TestAttachmentErrors(t *testing.T) {
	for _, name := range []string{"get_attachment", "get_attachment_content"} {
		t.Run(name, func(t *testing.T) {
			session := testutil.NewGETSession(t, registerReads, "/attachments/42", `{`)
			testutil.CallToolError(t, session, name, map[string]string{"attachment_id": "0"}, "attachment_id must be a positive numeric ID")
			testutil.CallToolError(t, session, name, map[string]string{"attachment_id": "42"}, "fetch attachment")
		})
	}
}
