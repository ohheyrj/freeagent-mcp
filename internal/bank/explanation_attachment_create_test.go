package bank

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"

	"freeagent-mcp/internal/testutil"
)

const uploadTool = "create_bank_transaction_explanation_attachment"

func uploadSession(t *testing.T, rt testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	return testutil.NewSession(t, func(s *mcp.Server) {
		Register(s, testutil.NewClient(t, rt), &sync.Mutex{}, Options{ExplanationAttachmentCreate: true})
	})
}

func uploadArgs() map[string]string {
	return map[string]string{"explanation_id": "73", "file_name": "receipt.png", "content_type": "image/png", "data": "AAH/", "description": "Parts"}
}

func TestUploadExplanationAttachment(t *testing.T) {
	session := uploadSession(t, func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodPost || r.URL.String() != freeagent.DefaultBaseURL+"/bank_transaction_explanations/73/attachments" {
			return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		var body struct{ Attachments []map[string]string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, err
		}
		if len(body.Attachments) != 1 {
			return nil, fmt.Errorf("expected exactly one file")
		}
		file := body.Attachments[0]
		if file["data"] != "AAH/" || file["file_name"] != "receipt.png" || file["content_type"] != "image/png" || file["description"] != "Parts" {
			t.Error("unexpected attachment payload")
		}
		return testutil.JSONResponse(http.StatusCreated, `{"attachments":[{"file_name":"old.pdf"},{"file_name":"receipt.png","file_size":3,"content_src":"private"}]}`), nil
	})
	out := testutil.CallToolOK(t, session, uploadTool, uploadArgs())
	files, ok := out["attachments"].([]any)
	if !ok || len(files) != 2 {
		t.Fatal("expected the full attachment list")
	}
	row := files[1].(map[string]any)
	if row["file_name"] != "receipt.png" || row["data"] != nil || row["content_src"] != nil {
		t.Error("expected attachment metadata only")
	}
}

func TestInvalidExplanationUpload(t *testing.T) {
	session := uploadSession(t, func(*http.Request) (*http.Response, error) {
		t.Error("invalid file reached FreeAgent")
		return nil, fmt.Errorf("unexpected request")
	})
	for _, tc := range []struct{ field, value, want string }{
		{"explanation_id", "0", "explanation_id must be"}, {"file_name", " ", "file_name"}, {"file_name", "../file", "file_name"}, {"content_type", "text", "content_type"}, {"data", "", "base64"}, {"data", "not base64", "base64"},
	} {
		args := uploadArgs()
		args[tc.field] = tc.value
		testutil.CallToolError(t, session, uploadTool, args, tc.want)
	}
}

func TestExplanationUploadLimit(t *testing.T) {
	for _, size := range []int{5_000_000, 5_000_001, 5_000_002} {
		in := explanationAttachmentInput{ExplanationID: "1", FileName: "file.pdf", ContentType: "application/pdf", Data: base64.StdEncoding.EncodeToString(make([]byte, size))}
		opts, err := in.options()
		if size == 5_000_000 {
			if err != nil || len(opts.Data) != size {
				t.Fatalf("valid file rejected: %v", err)
			}
		} else if err == nil || !strings.Contains(err.Error(), "5 MB") {
			t.Errorf("expected size error for %d bytes, got %v", size, err)
		}
	}
}

func TestExplanationUploadErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   string
	}{{403, "api error 403"}, {201, "check FreeAgent before retrying"}} {
		session := uploadSession(t, func(*http.Request) (*http.Response, error) { return testutil.JSONResponse(tc.status, `{}`), nil })
		testutil.CallToolError(t, session, uploadTool, uploadArgs(), tc.want)
	}
}
