package tools

import (
	"testing"

	"freeagent-mcp/internal/testutil"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/freeagent/freeagent"
)

func TestToolDiscovery(t *testing.T) {
	tools := listToolsForTest(t, Permissions{})
	const expectedNumber = 19

	if got := len(tools); got != expectedNumber {
		t.Fatalf("expected %d tools, got %d", expectedNumber, got)
	}

	listed := make(map[string]bool)
	for _, tool := range tools {
		listed[tool.Name] = true
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q is not marked read-only", tool.Name)
		}
	}
	for _, name := range []string{
		"list_vat_returns", "get_vat_return",
		"list_corporation_tax_returns", "get_corporation_tax_return",
		"list_self_assessment_returns", "get_self_assessment_return",
	} {
		if !listed[name] {
			t.Errorf("tool %q is not discoverable by default", name)
		}
	}
}

func TestWriteToolDiscovery(t *testing.T) {
	flags := []struct {
		env, tool string
	}{
		{"FA_TIMESLIPS_CREATE", "create_timeslip"},
		{"FA_TIMESLIPS_UPDATE", "update_timeslip"},
		{"FA_TIMESLIPS_DELETE", "delete_timeslip"},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_CREATE", "create_bank_transaction_explanation"},
		{"FA_BANK_TRANSACTION_EXPLANATIONS_APPROVE", "approve_bank_transaction_explanation"},
	}
	for _, flag := range flags {
		t.Setenv(flag.env, "false")
	}

	for _, flag := range flags {
		for _, value := range []string{"false", "true"} {
			t.Run(flag.tool+"/"+value, func(t *testing.T) {
				t.Setenv(flag.env, value)
				perms, err := LoadPermissions()
				if err != nil {
					t.Fatalf("load permissions: %v", err)
				}

				enabled := value == "true"
				listed := make(map[string]bool)
				for _, tool := range listToolsForTest(t, perms) {
					listed[tool.Name] = true

					// Only the enabled tool may be advertised as writable.
					isEnabledTool := enabled && tool.Name == flag.tool
					wantReadOnly := !isEnabledTool
					readOnly := tool.Annotations != nil && tool.Annotations.ReadOnlyHint
					if readOnly != wantReadOnly {
						t.Errorf("%q read-only hint = %t, want %t", tool.Name, readOnly, wantReadOnly)
					}
				}

				// Check visibility by name, even if a disabled tool is marked read-only.
				for _, writeTool := range flags {
					wantListed := enabled && writeTool.tool == flag.tool
					if gotListed := listed[writeTool.tool]; gotListed != wantListed {
						t.Errorf("%s=%s: %q discoverable = %t, want %t", flag.env, value, writeTool.tool, gotListed, wantListed)
					}
				}
			})
		}
	}
}

func listToolsForTest(t *testing.T, perms Permissions) []*mcp.Tool {
	t.Helper()
	session := testutil.NewSession(t, func(server *mcp.Server) {
		Register(server, &freeagent.Client{}, perms)
	})

	result, err := session.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}

	return result.Tools
}
