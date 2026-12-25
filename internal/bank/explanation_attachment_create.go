package bank

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"mime"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fabank "github.com/ohheyrj/go-freeagent/bank"

	"freeagent-mcp/internal/ids"
)

// explanationAttachmentInput carries one file inline, never a server-side path.
type explanationAttachmentInput struct {
	ExplanationID string `json:"explanation_id" jsonschema:"Numeric ID from list_bank_transaction_explanations, not a transaction ID."`
	FileName      string `json:"file_name" jsonschema:"Original filename, without a directory path."`
	ContentType   string `json:"content_type" jsonschema:"File MIME type, for example image/png or application/pdf."`
	Data          string `json:"data" jsonschema:"Standard base64 file contents without a data URI prefix or line breaks. Maximum 5000000 decoded bytes."`
	Description   string `json:"description,omitempty" jsonschema:"Optional description of this attachment."`
}

// options bounds the allocation before decoding. The SDK encodes raw bytes on upload.
func (in explanationAttachmentInput) options() (fabank.CreateTransactionExplanationAttachmentOptions, error) {
	const maxBytes = 5_000_000
	var opts fabank.CreateTransactionExplanationAttachmentOptions
	if err := ids.ValidatePositive("explanation_id", in.ExplanationID); err != nil {
		return opts, err
	}
	name := strings.TrimSpace(in.FileName)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00\r\n") {
		return opts, errors.New("file_name must be a nonblank filename without a path")
	}
	mediaType, _, err := mime.ParseMediaType(in.ContentType)
	if err != nil || !strings.Contains(mediaType, "/") || strings.Contains(mediaType, "*") {
		return opts, errors.New("content_type must be a valid file MIME type")
	}
	if len(in.Data) > base64.StdEncoding.EncodedLen(maxBytes) {
		return opts, errors.New("attachment exceeds the 5 MB limit")
	}
	data, err := base64.StdEncoding.Strict().DecodeString(in.Data)
	if err != nil || len(data) == 0 || strings.ContainsAny(in.Data, "\r\n") {
		return opts, errors.New("data must be nonempty base64 without line breaks")
	}
	if len(data) > maxBytes {
		return opts, errors.New("attachment exceeds the 5 MB limit")
	}
	opts.Data = data
	opts.FileName = name
	opts.ContentType = mediaType
	opts.Description = in.Description
	return opts, nil
}

// registerCreateExplanationAttachment adds an opt-in upload without enabling explanation edits.
func registerCreateExplanationAttachment(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_bank_transaction_explanation_attachment"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Upload one file to an existing bank transaction explanation immediately. Returns metadata for all its attachments. Check the list before retrying to avoid duplicates.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input explanationAttachmentInput) (*mcp.CallToolResult, any, error) {
		opts, err := input.options()
		if err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()
		attachments, err := fabank.CreateTransactionExplanationAttachment(ctx, client, input.ExplanationID, opts)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"attachments": attachments}, nil
	})
}
