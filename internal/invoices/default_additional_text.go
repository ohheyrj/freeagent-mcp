package invoices

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

// registerGetInvoiceDefaultAdditionalText adds the read-only get_invoice_default_additional_text tool to server.
func registerGetInvoiceDefaultAdditionalText(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_invoice_default_additional_text"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the company's default additional text used when creating invoices in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fainvoices.GetDefaultAdditionalText(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"default_additional_text": result}, nil
	})
}
