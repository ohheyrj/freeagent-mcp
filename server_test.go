package main

import (
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestToolDiscovery(t *testing.T) {
	tools := listToolsForTest(t, toolPermissions{})

	if got := len(tools); got != 6 {
		t.Fatalf("expected 6 tools, got %d", got)
	}

	for _, tool := range tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q is not marked read-only", tool.Name)
		}
	}
}

func TestToolDiscoveryWithWriteToolEnabled(t *testing.T) {
	tests := []struct {
		tool  string
		perms toolPermissions
	}{
		{"create_timeslip", toolPermissions{TimeslipsCreate: true}},
		{"update_timeslip", toolPermissions{TimeslipsUpdate: true}},
		{"delete_timeslip", toolPermissions{TimeslipsDelete: true}},
	}

	for _, test := range tests {
		t.Run(test.tool, func(t *testing.T) {
			var writeTools []string
			for _, tool := range listToolsForTest(t, test.perms) {
				switch tool.Name {
				case "create_timeslip", "update_timeslip", "delete_timeslip":
					writeTools = append(writeTools, tool.Name)
					if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
						t.Errorf("write tool %q is marked read-only", tool.Name)
					}
				default:
					if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
						t.Errorf("tool %q is not marked read-only", tool.Name)
					}
				}
			}
			if !slices.Equal(writeTools, []string{test.tool}) {
				t.Errorf("expected only %s as a write tool, got %v", test.tool, writeTools)
			}
		})
	}
}

func listToolsForTest(t *testing.T, perms toolPermissions) []*mcp.Tool {
	t.Helper()
	session := connectForTest(t, &freeagent.Client{}, perms)

	result, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	return result.Tools
}
