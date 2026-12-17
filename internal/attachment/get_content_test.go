package attachment

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestGetAttachmentContent(t *testing.T) {
	for _, tc := range []struct {
		name, data, mimeType string
	}{
		{"PDF", "%PDF-1.7\n%\xff\x00", "application/pdf"},
		{"PNG", "\x89PNG\r\n\x1a\n\x00\xff", "image/png"},
		{"unknown", "\x00\x01\xff", "application/octet-stream"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			session := downloadSession(t, http.StatusOK, strings.NewReader(tc.data))
			got := testutil.CallToolResource(t, session, "get_attachment_content", map[string]string{"attachment_id": "42"})
			if got.URI != "freeagent://attachments/42" || got.MIMEType != tc.mimeType || !bytes.Equal(got.Blob, []byte(tc.data)) {
				t.Fatalf("unexpected resource: %#v", got)
			}
		})
	}
}

func TestAttachmentDownloadErrors(t *testing.T) {
	args := map[string]string{"attachment_id": "42"}
	const name = "get_attachment_content"
	missing := testutil.NewGETSession(t, Register, "/attachments/42", `{"attachment":{}}`)
	testutil.CallToolError(t, missing, name, args, "no content URL available")
	denied := downloadSession(t, http.StatusForbidden, http.NoBody)
	testutil.CallToolError(t, denied, name, args, "unexpected HTTP status 403")
	oversized := downloadSession(t, http.StatusOK, bytes.NewReader(make([]byte, (20<<20)+1)))
	testutil.CallToolError(t, oversized, name, args, "exceeds the maximum download size")
}

func downloadSession(t *testing.T, status int, body io.Reader) *mcp.ClientSession {
	t.Helper()
	const downloadURL = "https://files.example/receipt"
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet {
			return nil, fmt.Errorf("unexpected method %s", r.Method)
		}
		switch r.URL.String() {
		case freeagent.BaseURL + "/attachments/42":
			return testutil.JSONResponse(http.StatusOK, fmt.Sprintf(`{"attachment":{"content_src":%q}}`, downloadURL)), nil
		case downloadURL:
			if r.Header.Get("Authorization") != "" {
				t.Error("FreeAgent authorization forwarded to download host")
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(body)}, nil
		default:
			return nil, fmt.Errorf("unexpected URL %s", r.URL)
		}
	})
	return testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}, &sync.Mutex{})
	})
}
