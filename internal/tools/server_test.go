package tools

import (
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestToolDiscovery(t *testing.T) {
	tools := listToolsForTest(t, Permissions{})
	expectedNumber := 11

	if got := len(tools); got != expectedNumber {
		t.Fatalf("expected %d tools, got %d", expectedNumber, got)
	}

	for _, tool := range tools {
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q is not marked read-only", tool.Name)
		}
	}
}

func TestToolDiscoveryWithTimeslipsCreateEnabled(t *testing.T) {
	tools := listToolsForTest(t, Permissions{TimeslipsCreate: true})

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
	tools := listToolsForTest(t, Permissions{TimeslipsCreate: false})

	for _, tool := range tools {
		if tool.Name == "create_timeslip" {
			t.Fatal("expected create_timeslip not to be listed when creation is disabled")
		}
	}
}

func TestToolDiscoveryWithTimeslipsUpdateEnabled(t *testing.T) {
	tools := listToolsForTest(t, Permissions{TimeslipsUpdate: true})

	foundUpdate := false
	for _, tool := range tools {
		switch tool.Name {
		case "update_timeslip":
			foundUpdate = true
			if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
				t.Error("update_timeslip must not be marked read-only")
			}
		case "create_timeslip", "delete_timeslip":
			t.Errorf("%s was listed when only updates were enabled", tool.Name)
		}
	}
	if !foundUpdate {
		t.Fatal("expected update_timeslip to be listed when updates are enabled")
	}

}

func TestToolDiscoveryWithTimeslipsUpdateDisabled(t *testing.T) {
	tools := listToolsForTest(t, Permissions{TimeslipsUpdate: false})

	for _, tool := range tools {
		if tool.Name == "update_timeslip" {
			t.Fatal("expected update_timeslip not to be listed when update is disabled")
		}
	}
}

func TestToolDiscoveryWithTimeslipsDeleteEnabled(t *testing.T) {
	tools := listToolsForTest(t, Permissions{TimeslipsDelete: true})

	foundDelete := false
	for _, tool := range tools {
		switch tool.Name {
		case "delete_timeslip":
			foundDelete = true
			if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
				t.Error("delete_timeslip must not be marked read-only")
			}
		case "create_timeslip", "update_timeslip":
			t.Errorf("%s was listed when only deletion was enabled", tool.Name)
		}
	}
	if !foundDelete {
		t.Fatal("expected delete_timeslip to be listed when deletes are enabled")
	}

}

func TestToolDiscoveryWithTimeslipsDeleteDisabled(t *testing.T) {
	tools := listToolsForTest(t, Permissions{TimeslipsDelete: false})

	for _, tool := range tools {
		if tool.Name == "delete_timeslip" {
			t.Fatal("expected delete_timeslip not to be listed when delete is disabled")
		}
	}
}

func TestBankExplanationCreateDiscovery(t *testing.T) {
	const flag = "FA_BANK_TRANSACTION_EXPLANATIONS_CREATE"
	const toolName = "create_bank_transaction_explanation"
	for _, name := range []string{"FA_TIMESLIPS_CREATE", "FA_TIMESLIPS_UPDATE", "FA_TIMESLIPS_DELETE"} {
		t.Setenv(name, "false")
	}

	for _, enabled := range []string{"false", "true"} {
		t.Run(enabled, func(t *testing.T) {
			t.Setenv(flag, enabled)
			perms, err := LoadPermissions()
			if err != nil {
				t.Fatalf("load permissions: %v", err)
			}
			found := false
			for _, tool := range listToolsForTest(t, perms) {
				if tool.Name == toolName {
					found = true
					if tool.Annotations != nil && tool.Annotations.ReadOnlyHint {
						t.Errorf("%s must not be marked read-only", toolName)
					}
				} else if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
					t.Errorf("unexpected write tool %q", tool.Name)
				}
			}
			if found != (enabled == "true") {
				t.Errorf("%s=%s: %s discoverable = %t", flag, enabled, toolName, found)
			}
		})
	}
}

func listToolsForTest(t *testing.T, perms Permissions) []*mcp.Tool {
	t.Helper()
	ctx := t.Context()
	server := mcp.NewServer(&mcp.Implementation{Name: "freeagent-mcp"}, nil)
	Register(server, &freeagent.Client{}, perms)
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
