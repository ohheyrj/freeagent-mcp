package bank

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestApproveTransactionExplanation(t *testing.T) {
	transport := testutil.RoundTripFunc(func(r *http.Request) (*http.Response, error) {
		wantURL := freeagent.BaseURL + "/bank_transaction_explanations/73"
		if r.Method != http.MethodPut || r.URL.String() != wantURL {
			t.Errorf("expected PUT %s, got %s %s", wantURL, r.Method, r.URL)
		}
		if r.Body == nil || r.Body == http.NoBody {
			return nil, fmt.Errorf("expected PUT request to have a JSON body")
		}
		defer r.Body.Close()

		var body map[string]map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			return nil, fmt.Errorf("decode explanation payload: %w", err)
		}

		explanation := body["bank_transaction_explanation"]
		markedForReview, present := explanation["marked_for_review"]
		if len(body) != 1 || len(explanation) != 1 || !present || markedForReview != false {
			t.Errorf("expected only marked_for_review: false under bank_transaction_explanation, got %#v", body)
		}

		return testutil.JSONResponse(http.StatusOK,
			`{"bank_transaction_explanation":{"marked_for_review":false}}`), nil

	})

	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, faClient, &sync.Mutex{}, Options{ExplanationApprove: true})
	})

	output := testutil.CallToolOK(t, session, "approve_bank_transaction_explanation", map[string]any{"explanation_id": "73"})
	if output["approved"] != true || output["explanation_id"] != "73" {
		t.Fatalf("expected confirmation that explanation 73 was approved, got %v", output)
	}
}
