package creditnotes

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	facreditnotes "github.com/ohheyrj/go-freeagent/creditnotes"
)

func registerGetCreditNotePDF(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_credit_note_pdf"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Download a FreeAgent credit note as a PDF using its numeric ID. Returns an embedded MCP resource.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("credit_note_id", input.CreditNoteID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := facreditnotes.GetPDF(ctx, client, input.CreditNoteID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.EmbeddedResource{
					Resource: &mcp.ResourceContents{
						URI:      "freeagent://credit_notes/" + input.CreditNoteID + "/pdf",
						MIMEType: "application/pdf",
						Blob:     result,
					},
				},
			},
		}, nil, nil
	})
}
