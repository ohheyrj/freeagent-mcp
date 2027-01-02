package notes

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fanotes "github.com/ohheyrj/go-freeagent/notes"
)

// parentInput selects the contact or project that owns a note. The SDK rejects
// anything other than exactly one valid ID before sending a request.
type parentInput struct {
	ContactID string `json:"contact_id,omitempty" jsonschema:"Numeric contact ID from list_contacts. Supply exactly one of contact_id or project_id."`
	ProjectID string `json:"project_id,omitempty" jsonschema:"Numeric project ID from list_projects. Supply exactly one of contact_id or project_id."`
}

func (in parentInput) parent() fanotes.Parent {
	return fanotes.Parent{ContactID: in.ContactID, ProjectID: in.ProjectID}
}

// registerListNotes adds list_notes, which returns all pages of notes for one contact or project.
func registerListNotes(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_notes"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List all notes on one FreeAgent contact or project. Supply exactly one of contact_id or project_id.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input parentInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fanotes.List(ctx, client, input.parent())
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"notes": result}, nil
	})
}
