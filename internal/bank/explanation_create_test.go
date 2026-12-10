package bank

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestCreateBankTransactionExplanation(t *testing.T) {
	transactionURL := strings.TrimRight(freeagent.BaseURL, "/") + "/bank_transactions/99"
	categoryURL := strings.TrimRight(freeagent.BaseURL, "/") + "/categories/001"
	explanationURL := strings.TrimRight(freeagent.BaseURL, "/") + "/bank_transaction_explanations/73"

	for _, test := range []struct {
		name              string
		unexplainedAmount string
		wantError         string
	}{
		{name: "fully unexplained", unexplainedAmount: "-25.0"},
		{name: "partially explained", unexplainedAmount: "-10.00", wantError: "transaction 99 is not fully unexplained"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var posts int
			transport := explanationTestTransport(func(r *http.Request) (*http.Response, error) {
				w := httptest.NewRecorder()
				w.Header().Set("Content-Type", "application/json")
				if r.Method == http.MethodPost {
					posts++
					if test.wantError != "" {
						return nil, fmt.Errorf("must not send a POST for an ineligible transaction")
					}
				}
				switch r.Method + " " + r.URL.Path {
				case "GET /v2/categories":
					fmt.Fprintf(w, `{"admin_expenses_categories":[{"nominal_code":"001","url":%q}]}`, categoryURL)
				case "GET /v2/bank_transactions/99":
					fmt.Fprintf(w, `{"bank_transaction":{"amount":"-25.00","unexplained_amount":%q,"dated_on":"2026-12-01"}}`, test.unexplainedAmount)
				case "POST /v2/bank_transaction_explanations":
					defer r.Body.Close()
					var body map[string]map[string]string
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						return nil, fmt.Errorf("decode explanation payload: %w", err)
					}
					want := map[string]string{
						"bank_transaction": transactionURL,
						"category":         categoryURL,
						"dated_on":         "2026-12-01",
						"gross_value":      "-25.00",
						"description":      "Office supplies",
					}
					if len(body) != 1 || !maps.Equal(body["bank_transaction_explanation"], want) {
						return nil, fmt.Errorf("unexpected explanation payload: got %v, want %v under bank_transaction_explanation", body, want)
					}
					w.WriteHeader(http.StatusCreated)
					fmt.Fprintf(w, `{"bank_transaction_explanation":{"url":%q}}`, explanationURL)
				default:
					return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				return w.Result(), nil
			})

			ctx := t.Context()
			server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
			faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
			Register(server, faClient, &sync.Mutex{}, Options{ExplanationCreate: true})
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
				Name: "create_bank_transaction_explanation",
				Arguments: map[string]any{
					"transaction_id": "99",
					"category_code":  "001",
					"description":    "Office supplies",
				},
			})
			if err != nil {
				t.Fatalf("call create_bank_transaction_explanation: %v", err)
			}
			var message string
			for _, content := range result.Content {
				if text, ok := content.(*mcp.TextContent); ok {
					message += text.Text
				}
			}
			if test.wantError != "" {
				if !result.IsError || !strings.Contains(message, test.wantError) {
					t.Errorf("expected tool error containing %q, got %q", test.wantError, message)
				}
				if posts != 0 {
					t.Errorf("sent %d POST requests for an ineligible transaction", posts)
				}
				return
			}
			if result.IsError {
				t.Fatalf("tool error: %s", message)
			}
			if posts != 1 {
				t.Errorf("expected one POST request, got %d", posts)
			}
			output, ok := result.StructuredContent.(map[string]any)
			if !ok {
				t.Fatalf("expected structured output, got %T", result.StructuredContent)
			}
			explanation, ok := output["explanation"].(map[string]any)
			if !ok || explanation["url"] != explanationURL {
				t.Errorf("expected created explanation URL %s, got %v", explanationURL, output["explanation"])
			}
		})
	}
}
