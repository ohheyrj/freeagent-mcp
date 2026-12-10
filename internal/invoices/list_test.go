package invoices

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

type invoiceTestTransport func(*http.Request) (*http.Response, error)

func (f invoiceTestTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestListInvoicesFiltersByView(t *testing.T) {
	const reference = "INV-042"
	wantURL := freeagent.BaseURL + "/invoices"
	transport := invoiceTestTransport(func(r *http.Request) (*http.Response, error) {
		endpoint := *r.URL
		endpoint.RawQuery = ""
		if r.Method != http.MethodGet || endpoint.String() != wantURL || r.URL.Query().Get("view") != "overdue" {
			return nil, fmt.Errorf("expected GET %s with view=overdue, got %s %s", wantURL, r.Method, r.URL)
		}
		w := httptest.NewRecorder()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"invoices":[{"reference":%q,"status":"Overdue"}]}`, reference)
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
		Name:      "list_invoices",
		Arguments: map[string]any{"view": "overdue"},
	})
	if err != nil {
		t.Fatalf("call list_invoices: %v", err)
	}
	if result.IsError {
		for _, content := range result.Content {
			if text, ok := content.(*mcp.TextContent); ok {
				t.Log(text.Text)
			}
		}
		t.Fatal("list_invoices returned a tool error")
	}
	output, ok := result.StructuredContent.(map[string]any)
	if !ok {
		t.Fatalf("expected structured output, got %T", result.StructuredContent)
	}
	invoices, ok := output["invoices"].([]any)
	if !ok || len(invoices) != 1 {
		t.Fatalf("expected one invoice, got %v", output["invoices"])
	}
	invoice, ok := invoices[0].(map[string]any)
	if !ok || invoice["reference"] != reference || invoice["status"] != "Overdue" {
		t.Errorf("expected overdue invoice %s, got %v", reference, invoices[0])
	}
}
