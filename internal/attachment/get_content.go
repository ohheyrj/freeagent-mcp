package attachment

import (
	"context"
	"log/slog"
	"net/http"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faattachments "github.com/ohheyrj/go-freeagent/attachments"
)

func registerGetAttachmentContent(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_attachment_content"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Download the original file for a FreeAgent attachment by its numeric ID. Returns an embedded MCP resource with a detected MIME type. Maximum file size is 20 MiB.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input attachmentInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("attachment_id", input.AttachmentID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := faattachments.GetContent(ctx, client, input.AttachmentID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.EmbeddedResource{
					Resource: &mcp.ResourceContents{
						URI:      "freeagent://attachments/" + input.AttachmentID,
						MIMEType: http.DetectContentType(result),
						Blob:     result,
					},
				},
			},
		}, nil, nil
	})
}
