package notes

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fanotes "github.com/ohheyrj/go-freeagent/notes"
)

type createNoteInput struct {
	parentInput
	Note string `json:"note" jsonschema:"Note text. Must not be blank."`
}

// registerCreateNote adds create_note. FreeAgent may return only the new note's URL.
func registerCreateNote(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "create_note"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Add a note to one FreeAgent contact or project. Supply exactly one of contact_id or project_id. This takes effect immediately without confirmation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(false)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input createNoteInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		note, err := fanotes.Create(ctx, client, input.parent(), input.Note)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"note": note}, nil
	})
}
