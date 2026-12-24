package tools

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faprojects "github.com/ohheyrj/go-freeagent/projects"
)

type listProjectInput struct {
	View string `json:"view,omitempty"`
}

func registerProjectTools(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "list_projects",
		Description: "List projects in FreeAgent.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listProjectInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()
		projects, err := faprojects.List(ctx, client, input.View)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", "list_projects", "outcome", "success")
		return nil, map[string]any{"projects": projects}, nil
	})
}

type getProjectInput struct {
	ProjectID string `json:"project_id" jsonschema:"Numeric ID from the end of the invoice's project URL. For example, use 42 for /projects/42."`
}

func registerGetProject(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_project"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent project.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getProjectInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("project_id", input.ProjectID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := faprojects.Get(ctx, client, input.ProjectID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"project": result}, nil
	})
}
