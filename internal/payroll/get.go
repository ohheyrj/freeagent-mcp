package payroll

import (
	"context"
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fapayroll "github.com/ohheyrj/go-freeagent/payroll"
)

// getPayrollInput identifies a zero-based period within a UK tax year.
type getPayrollInput struct {
	Year   int `json:"year" jsonschema:"Four-digit ending year of the UK tax year. For example, use 2026 for the 2025/26 tax year."`
	Period int `json:"period" jsonschema:"Zero-based payroll period number, from 0 to 11."`
}

// registerGetPayroll adds the read-only get_payroll tool to server.
// It returns a single payroll period and its payslips.
func registerGetPayroll(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_payroll"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get one UK payroll period and its payslips from FreeAgent. Contains sensitive employee pay information.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getPayrollInput) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fapayroll.Get(ctx, client, input.Year, input.Period)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"period": result}, nil
	})
}
