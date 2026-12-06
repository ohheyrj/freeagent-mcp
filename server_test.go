package main

import (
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

func TestToolDiscoveryWithTimeslipsCreateEnabled(t *testing.T) {
	tools := listToolsForTest(t, toolPermissions{TimeslipsCreate: true})

	for _, tool := range tools {
		if tool.Name == "create_timeslip" {
			if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
				t.Fatal("create_timeslip must not be marked read-only")
			}
			return
		}
	}

	t.Fatal("expected create_timeslip to be listed when creation is enabled")
}

func TestToolDiscoveryWithTimeslipsCreateDisabled(t *testing.T) {
	tools := listToolsForTest(t, toolPermissions{TimeslipsCreate: false})

	for _, tool := range tools {
		if tool.Name == "create_timeslip" {
			t.Fatal("expected create_timeslip not to be listed when creation is disabled")
		}
	}
}

func listToolsForTest(t *testing.T, perms toolPermissions) []*mcp.Tool {
	t.Helper()
	ctx := t.Context()
	server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
	registerTools(server, &freeagent.Client{}, perms)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("connect server: %v", err)
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("connect client: %v", err)
	}
	defer session.Close()

	result, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	return result.Tools
}
