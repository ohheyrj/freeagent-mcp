// Package attachment provides read-only MCP tools for FreeAgent attachments.
// get_attachment returns metadata including temporary download URLs.
// get_attachment_content embeds the original file (up to 20 MiB) in the tool
// result with a detected MIME type and a freeagent://attachments/{id} URI.
package attachment

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

// Register adds get_attachment and get_attachment_content to server.
// Both take a numeric attachment_id as a string. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerGetAttachment(server, client, mu)
	registerGetAttachmentContent(server, client, mu)
}
