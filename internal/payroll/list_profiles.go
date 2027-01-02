package payroll

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fapayrollprofiles "github.com/ohheyrj/go-freeagent/payrollprofiles"
)

// listPayrollProfilesInput selects a UK tax year and optionally one user.
type listPayrollProfilesInput struct {
	Year   int    `json:"year" jsonschema:"Four-digit ending year of the UK tax year. For example, use 2026 for the 2025/26 tax year."`
	UserID string `json:"user_id,omitempty" jsonschema:"Only return the profile for this numeric user ID from list_users. Omit for all users."`
}

// registerListPayrollProfiles adds the read-only list_payroll_profiles tool to server.
// It returns all matching pages under payroll_profiles.
func registerListPayrollProfiles(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_payroll_profiles"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List employee payroll profiles for a UK tax year in FreeAgent. Contains highly sensitive personal information, including dates of birth, home addresses, gender and pay and tax from previous employment.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listPayrollProfilesInput) (*mcp.CallToolResult, any, error) {
		if input.UserID != "" {
			if err := ids.ValidatePositive("user_id", input.UserID); err != nil {
				return nil, nil, err
			}
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fapayrollprofiles.List(ctx, client, fapayrollprofiles.ListOptions{Year: input.Year, UserID: input.UserID})
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"payroll_profiles": result}, nil
	})
}
