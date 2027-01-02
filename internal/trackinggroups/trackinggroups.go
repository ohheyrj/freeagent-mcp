// Package trackinggroups provides MCP tools for reading FreeAgent tracking groups.
package trackinggroups

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fatrackinggroups "github.com/ohheyrj/go-freeagent/trackinggroups"
)

// Register adds the read-only tracking group tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListTrackingGroups(server, client, mu)
	registerGetTrackingGroup(server, client, mu)
}

// listTrackingGroupsInput controls which groups and labels are returned and the order of groups.
type listTrackingGroupsInput struct {
	IncludeHidden bool   `json:"include_hidden,omitempty" jsonschema:"Include hidden groups and hidden labels. Defaults to false."`
	OrderBy       string `json:"order_by,omitempty" jsonschema:"Order groups by name, status or labels_count. Defaults to name."`
	Reverse       bool   `json:"reverse,omitempty" jsonschema:"Reverse the order of groups, not the labels within them. Defaults to false."`
}

// registerListTrackingGroups adds list_tracking_groups, which returns all pages under tracking_groups.
func registerListTrackingGroups(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_tracking_groups"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent tracking groups and their labels. Hidden groups and labels are excluded by default. Requires My Money access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listTrackingGroupsInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fatrackinggroups.List(ctx, client, fatrackinggroups.ListOptions{
			IncludeHidden: input.IncludeHidden,
			OrderBy:       input.OrderBy,
			ReverseOrder:  input.Reverse,
		})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"tracking_groups": result}, nil
	})
}

// getTrackingGroupInput identifies a tracking group by its numeric ID, not its full URL.
type getTrackingGroupInput struct {
	TrackingGroupID string `json:"tracking_group_id" jsonschema:"Numeric ID from the tracking group URL returned by list_tracking_groups. For example, use 42 for /tracking_groups/42."`
}

// registerGetTrackingGroup adds get_tracking_group, which returns one group under tracking_group.
func registerGetTrackingGroup(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_tracking_group"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent tracking group by ID with all its labels, including hidden ones. Works for hidden groups. Requires My Money access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getTrackingGroupInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("tracking_group_id", input.TrackingGroupID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fatrackinggroups.Get(ctx, client, input.TrackingGroupID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"tracking_group": result}, nil
	})
}
