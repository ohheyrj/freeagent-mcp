package categories

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type categoryTestTransport func(*http.Request) (*http.Response, error)

func (f categoryTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestListCategoriesIncludesSubAccounts(t *testing.T) {
	const nominalCode = "001-1"
	wantURL := freeagent.BaseURL + "/categories?sub_accounts=true"
	transport := categoryTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.Method != http.MethodGet || r.URL.String() != wantURL {
			return nil, fmt.Errorf("expected GET %s, got %s %s", wantURL, r.Method, r.URL)
		}
		w := httptest.NewRecorder()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"admin_expenses_categories":[{"nominal_code":%q,"description":"Office supplies"}],"cost_of_sales_categories":[],"income_categories":[],"general_categories":[]}`, nominalCode)
		return w.Result(), nil
	})

	ctx := t.Context()
	server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
	faClient := &freeagent.Client{HTTPClient: &http.Client{Transport: transport}}
	Register(server, faClient, &sync.Mutex{})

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
		Name:      "list_categories",
		Arguments: map[string]any{"include_sub_accounts": true},
	})
	if err != nil {
		t.Fatalf("call list_categories: %v", err)
	}
	if result.IsError {
		for _, content := range result.Content {
			if text, ok := content.(*mcp.TextContent); ok {
				t.Log(text.Text)
			}
		}
		t.Fatal("list_categories returned a tool error")
	}
	output, ok := result.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("expected structured output, got %T", result.StructuredContent)
	}
	groups, ok := output["categories"].(map[string]any)
	if !ok {
		t.Fatalf("expected categories object, got %v", output["categories"])
	}
	expenses, ok := groups["admin_expenses_categories"].([]any)
	if !ok || len(expenses) != 1 {
		t.Fatalf("expected one admin expense category, got %v", groups["admin_expenses_categories"])
	}
	category, ok := expenses[0].(map[string]any)
	if !ok || category["nominal_code"] != nominalCode || category["description"] != "Office supplies" {
		t.Errorf("expected office supplies category with code %q, got %v", nominalCode, expenses[0])
	}
}
