package notes

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fanotes "github.com/ohheyrj/go-freeagent/notes"
)

type updateNoteInput struct {
	noteIDInput
	Note string `json:"note" jsonschema:"Replacement text for the whole note. Must not be blank."`
}

// registerUpdateNote adds update_note, which replaces the whole note text.
func registerUpdateNote(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "update_note"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Replace the full text of a FreeAgent note. The previous text is overwritten immediately without confirmation.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true)},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input updateNoteInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("note_id", input.NoteID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()

		note, err := fanotes.Update(ctx, client, input.NoteID, input.Note)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"note": note}, nil
	})
}
