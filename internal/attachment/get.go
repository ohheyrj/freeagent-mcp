package attachment

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faattachments "github.com/ohheyrj/go-freeagent/attachments"
)

type attachmentInput struct {
	AttachmentID string `json:"attachment_id" jsonschema:"Numeric ID from the end of the attachment URL. For example, use 42 for /attachments/42."`
}

func registerGetAttachment(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_attachment"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get attachment metadata from FreeAgent, including filename, content type, file size, description and temporary download URLs. Does not download the file.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input attachmentInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("attachment_id", input.AttachmentID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := faattachments.Get(ctx, client, input.AttachmentID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"attachment": result}, nil
	})
}
