package invoices

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fainvoices "github.com/ohheyrj/go-freeagent/invoices"
)

func registerGetInvoicePDF(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_invoice_pdf"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Download a FreeAgent invoice as a PDF using its numeric invoice ID. Returns an embedded MCP resource.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("invoice_id", input.InvoiceID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fainvoices.GetPDF(ctx, client, input.InvoiceID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.EmbeddedResource{
					Resource: &mcp.ResourceContents{
						URI:      "freeagent://invoices/" + input.InvoiceID + "/pdf",
						MIMEType: "application/pdf",
						Blob:     result,
					},
				},
			},
		}, nil, nil
	})
}
