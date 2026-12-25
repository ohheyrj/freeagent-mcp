// Package attachment provides MCP tools for FreeAgent attachments.
// get_attachment returns metadata including temporary download URLs.
// get_attachment_content embeds the original file (up to 20 MiB) in the tool
// result with a detected MIME type and a freeagent://attachments/{id} URI.
package attachment

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faattachments "github.com/ohheyrj/go-freeagent/attachments"

	"freeagent-mcp/internal/deletion"
)

// Options controls attachment deletion. The zero value is read-only.
type Options struct{ Delete bool }

// Register adds attachment reads and optionally deletion. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerReads(server, client, mu)
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_attachment",
			"Delete a FreeAgent attachment by its attachment ID, not the ID of its parent record.",
			"attachment_id", func(in attachmentInput) string { return in.AttachmentID }, faattachments.Delete)
	}
}

func registerReads(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetAttachment(server, client, mu)
	registerGetAttachmentContent(server, client, mu)
}
