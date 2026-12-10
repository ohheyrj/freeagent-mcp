package bank

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type explanationTestTransport func(*http.Request) (*http.Response, error)

func (f explanationTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestBankExplanationReadTools(t *testing.T) {
	tests := []struct {
		tool, inputKey, id string
		path, bankAccount  string
		response           string
		resultKey          string
		wantFields         map[string]any
	}{
		{
			tool:        "list_bank_transaction_explanations",
			inputKey:    "account_id",
			id:          "42",
			path:        "/bank_transaction_explanations",
			bankAccount: freeagent.BaseURL + "/bank_accounts/42",
			response:    `{"bank_transaction_explanations":[{"url":"https://example.test/v2/bank_transaction_explanations/73","bank_transaction":"https://example.test/v2/bank_transactions/99"}]}`,
			resultKey:   "explanations",
			wantFields: map[string]any{
				"url":              "https://example.test/v2/bank_transaction_explanations/73",
				"bank_transaction": "https://example.test/v2/bank_transactions/99",
			},
		},
		{
			tool:      "list_bank_transaction_explanation_attachments",
			inputKey:  "explanation_id",
			id:        "73",
			path:      "/bank_transaction_explanations/73/attachments",
			response:  `{"attachments":[{"file_name":"receipt.pdf","content_type":"application/pdf","file_size":256}]}`,
			resultKey: "attachments",
			wantFields: map[string]any{
				"file_name":    "receipt.pdf",
				"content_type": "application/pdf",
				"file_size":    json.Number("256"),
			},
		},
	}

	for _, test := range tests {
		t.Run(test.tool, func(t *testing.T) {
			transport := explanationTestTransport(func(r *http.Request) (*http.Response, error) {
				endpoint := *r.URL
				endpoint.RawQuery = ""
				wantURL := freeagent.BaseURL + test.path
				if r.Method != http.MethodGet || endpoint.String() != wantURL {
					return nil, fmt.Errorf("expected GET %s, got %s %s", wantURL, r.Method, r.URL)
				}
				if got := r.URL.Query().Get("bank_account"); got != test.bankAccount {
					return nil, fmt.Errorf("expected bank_account %q, got %q", test.bankAccount, got)
				}
				w := httptest.NewRecorder()
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, test.response)
				return w.Result(), nil
			})

			ctx := t.Context()
			server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
			faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
			Register(server, faClient, &sync.Mutex{}, Options{})

			serverTransport, clientTransport := mcp.NewInMemoryTransports()
			serverSession, err := server.Connect(ctx, serverTransport, nil)
			if err != nil {
				t.Fatalf("connect server: %v", err)
			}
			defer serverSession.Close()

			client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
			session, err := client.Connect(ctx, clientTransport, nil)
			if err != nil {
				t.Fatalf("connect client: %v", err)
			}
			defer session.Close()

			result, err := session.CallTool(ctx, &mcp.CallToolParams{
				Name:      test.tool,
				Arguments: map[string]any{test.inputKey: test.id},
			})
			if err != nil {
				t.Fatalf("call tool: %v", err)
			}
			if result.IsError {
				for _, content := range result.Content {
					if text, ok := content.(*mcp.TextContent); ok {
						t.Log(text.Text)
					}
				}
				t.Fatal("expected successful tool result")
			}
			output, ok := result.StructuredContent.(map[string]any)
			if !ok {
				t.Fatalf("expected structured output, got %T", result.StructuredContent)
			}
			items, ok := output[test.resultKey].([]any)
			if !ok || len(items) != 1 {
				t.Fatalf("expected one item under %q, got %v", test.resultKey, output[test.resultKey])
			}
			item, ok := items[0].(map[string]any)
			if !ok {
				t.Fatalf("expected an item object, got %T", items[0])
			}
			for key, want := range test.wantFields {
				if got := item[key]; got != want {
					t.Errorf("%s = %v (%T), want %v (%T)", key, got, got, want, want)
				}
			}
		})
	}
}
