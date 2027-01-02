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

type noteIDInput struct {
	NoteID string `json:"note_id" jsonschema:"Numeric ID from the end of the note URL returned by list_notes."`
}

// registerGetNote adds the read-only get_note tool.
func registerGetNote(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_note"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent contact or project note by ID.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input noteIDInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("note_id", input.NoteID); err != nil {
			return nil, nil, err
		}
		mu.Lock()
		defer mu.Unlock()

		note, err := fanotes.Get(ctx, client, input.NoteID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")
		return nil, map[string]any{"note": note}, nil
	})
}
