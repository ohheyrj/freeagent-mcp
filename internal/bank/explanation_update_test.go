package bank

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func newExplanationSession(t *testing.T, transport testutil.RoundTripFunc) *mcp.ClientSession {
	t.Helper()
	client := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	return testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, client, &sync.Mutex{}, Options{ExplanationUpdate: true})
	})
}

func TestUpdateBankTransactionExplanation(t *testing.T) {
	categoryURL := freeagent.BaseURL + "/categories/456"
	for _, tc := range []struct {
		name string
		args map[string]string
		want map[string]string
	}{
		{"description only", map[string]string{"description": "Hosting"}, map[string]string{"description": "Hosting"}},
		{"clear description", map[string]string{"description": ""}, map[string]string{"description": ""}},
		{"category only", map[string]string{"category_code": " 001 "}, map[string]string{"category": categoryURL}},
		{"both", map[string]string{"category_code": "001", "description": "Hosting"}, map[string]string{"category": categoryURL, "description": "Hosting"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var puts int
			session := newExplanationSession(t, func(r *http.Request) (*http.Response, error) {
				if r.Method == http.MethodGet && r.URL.String() == freeagent.BaseURL+"/categories" && tc.want["category"] != "" {
					return testutil.JSONResponse(http.StatusOK, fmt.Sprintf(`{"admin_expenses_categories":[{"nominal_code":"001","url":%q}]}`, categoryURL)), nil
				}
				if r.Method != http.MethodPut || r.URL.String() != freeagent.BaseURL+"/bank_transaction_explanations/73" {
					return nil, fmt.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				puts++
				defer r.Body.Close()
				var body map[string]map[string]string
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					return nil, err
				}
				if len(body) != 1 || !maps.Equal(body["bank_transaction_explanation"], tc.want) {
					return nil, fmt.Errorf("got payload %#v, want only %#v under bank_transaction_explanation", body, tc.want)
				}
				return testutil.JSONResponse(http.StatusOK, `{}`), nil
			})
			tc.args["explanation_id"] = "73"
			output := testutil.CallToolOK(t, session, "update_bank_transaction_explanation", tc.args)
			if puts != 1 || output["updated"] != true || output["explanation_id"] != "73" {
				t.Fatalf("expected one update of explanation 73, got %d PUTs and %#v", puts, output)
			}
		})
	}
}

func TestExplanationInputValidation(t *testing.T) {
	session := newExplanationSession(t, func(r *http.Request) (*http.Response, error) {
		t.Errorf("invalid input reached FreeAgent: %s %s", r.Method, r.URL)
		return nil, fmt.Errorf("unexpected request")
	})
	const invalidID = "explanation_id must be a positive numeric ID"
	testutil.CallToolError(t, session, "get_bank_transaction_explanation", map[string]string{"explanation_id": "0"}, invalidID)
	testutil.CallToolError(t, session, "update_bank_transaction_explanation", map[string]string{"explanation_id": "bad", "category_code": "001"}, invalidID)
	testutil.CallToolError(t, session, "update_bank_transaction_explanation", map[string]string{"explanation_id": "73"}, "at least one of category_code or description is required")
}

func TestUpdateExplanationUnknownCategory(t *testing.T) {
	session := newExplanationSession(t, func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != freeagent.BaseURL+"/categories" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		return testutil.JSONResponse(http.StatusOK, `{"admin_expenses_categories":[]}`), nil
	})
	testutil.CallToolError(t, session, "update_bank_transaction_explanation", map[string]string{
		"explanation_id": "73", "category_code": "999", "description": "Hosting",
	}, "no category URL found for nominal code")
}

func TestExplanationAPIErrors(t *testing.T) {
	session := newExplanationSession(t, func(r *http.Request) (*http.Response, error) {
		return nil, fmt.Errorf("FreeAgent unavailable")
	})
	testutil.CallToolError(t, session, "get_bank_transaction_explanation", map[string]string{"explanation_id": "73"}, "FreeAgent unavailable")
	testutil.CallToolError(t, session, "update_bank_transaction_explanation", map[string]string{"explanation_id": "73", "description": "Hosting"}, "FreeAgent unavailable")
}
