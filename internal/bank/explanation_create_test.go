package bank

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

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
			transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {

				if r.Method == http.MethodPost {
					posts++
					if test.wantError != "" {
						return nil, fmt.Errorf("must not send a POST for an ineligible transaction")
					}
				}
				switch r.Method + " " + r.URL.Path {
				case "GET /v2/categories":
					return testutil.JSONResponse(http.StatusOK, fmt.Sprintf(`{"admin_expenses_categories":[{"nominal_code":"001","url":%q}]}`, categoryURL)), nil
				case "GET /v2/bank_transactions/99":
					return testutil.JSONResponse(http.StatusOK, fmt.Sprintf(`{"bank_transaction":{"amount":"-25.00","unexplained_amount":%q,"dated_on":"2026-12-01"}}`, test.unexplainedAmount)), nil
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
					return testutil.JSONResponse(http.StatusCreated, fmt.Sprintf(`{"bank_transaction_explanation":{"url":%q}}`, explanationURL)), nil
				default:
					return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
			})

			faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
			session := testutil.NewSession(t, func(server *mcp.Server) {
				Register(server, faClient, &sync.Mutex{}, Options{ExplanationCreate: true})
			})

			const toolName = "create_bank_transaction_explanation"
			args := map[string]any{
				"transaction_id": "99",
				"category_code":  "001",
				"description":    "Office supplies",
			}
			if test.wantError != "" {
				testutil.CallToolError(t, session, toolName, args, test.wantError)
				if posts != 0 {
					t.Errorf("sent %d POST requests for an ineligible transaction", posts)
				}
				return
			}
			output := testutil.CallToolOK(t, session, toolName, args)
			if posts != 1 {
				t.Errorf("expected one POST request, got %d", posts)
			}

			explanation, ok := output["explanation"].(map[string]any)
			if !ok || explanation["url"] != explanationURL {
				t.Errorf("expected created explanation URL %s, got %v", explanationURL, output["explanation"])
			}
		})
	}
}
