// Package projects provides MCP tools for FreeAgent projects.
package projects

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/deletion"
	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faprojects "github.com/ohheyrj/go-freeagent/projects"
)

// listProjectInput filters projects by their FreeAgent view.
type listProjectInput struct {
	View string `json:"view,omitempty" jsonschema:"Filter by active, completed, cancelled or hidden. Omit for the default view."`
}

// Options enables individual project writes. The zero value is read-only.
type Options struct{ Create, Update, Delete bool }

// Register adds project reads and any enabled writes. mu serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerListProjects(server, client, mu)
	registerGetProject(server, client, mu)
	if opts.Create {
		registerCreateProject(server, client, mu)
	}
	if opts.Update {
		registerUpdateProject(server, client, mu)
	}
	if opts.Delete {
		deletion.ByID(server, client, mu, "delete_project",
			"Delete a FreeAgent project by its project ID.",
			"project_id", func(in getProjectInput) string { return in.ProjectID }, faprojects.Delete)
	}
}

// registerListProjects adds the read-only list_projects tool.
func registerListProjects(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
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

// getProjectInput identifies a project for retrieval or deletion.
type getProjectInput struct {
	ProjectID string `json:"project_id" jsonschema:"Numeric ID from the project URL returned by list_projects. For example, use 42 for /projects/42."`
}

// registerGetProject adds the read-only get_project tool.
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
