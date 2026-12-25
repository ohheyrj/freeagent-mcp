package payroll

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fapayroll "github.com/ohheyrj/go-freeagent/payroll"
)

// listPayrollInput identifies a UK tax year by its ending year.
type listPayrollInput struct {
	Year int `json:"year" jsonschema:"Four-digit ending year of the UK tax year. For example, use 2026 for the 2025/26 tax year."`
}

// registerListPayroll adds the read-only list_payroll tool to server.
// It returns payroll periods and payments for the requested UK tax year.
func registerListPayroll(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_payroll"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List payroll periods and payments for a UK tax year in FreeAgent. Contains sensitive payroll information.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listPayrollInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fapayroll.List(ctx, client, input.Year)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"payroll": result}, nil
	})
}
