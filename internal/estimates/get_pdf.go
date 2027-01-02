package estimates

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faestimates "github.com/ohheyrj/go-freeagent/estimates"
)

// registerGetEstimatePDF adds the read-only get_estimate_pdf tool.
func registerGetEstimatePDF(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_estimate_pdf"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Download a FreeAgent estimate as a PDF using its numeric ID. Returns an embedded MCP resource.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input estimateIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("estimate_id", input.EstimateID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		result, err := faestimates.GetPDF(ctx, client, input.EstimateID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.EmbeddedResource{
					Resource: &mcp.ResourceContents{
						URI:      "freeagent://estimates/" + input.EstimateID + "/pdf",
						MIMEType: "application/pdf",
						Blob:     result,
					},
				},
			},
		}, nil, nil
	})
}
