// Package finalaccountsreports provides MCP tools for reading FreeAgent final accounts reports.
package finalaccountsreports

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/dates"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fafinalaccountsreports "github.com/ohheyrj/go-freeagent/finalaccountsreports"
)

// Register adds the read-only final accounts report tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListFinalAccountsReports(server, client, mu)
	registerGetFinalAccountsReport(server, client, mu)
}

// registerListFinalAccountsReports adds list_final_accounts_reports, which returns all pages under final_accounts_reports.
func registerListFinalAccountsReports(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_final_accounts_reports"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List FreeAgent final accounts reports with their accounting periods, filing due dates and filing status.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fafinalaccountsreports.List(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"final_accounts_reports": result}, nil
	})
}

// getFinalAccountsReportInput identifies a report by its period end date.
type getFinalAccountsReportInput struct {
	PeriodEndsOn string `json:"period_ends_on" jsonschema:"Accounting period end date in YYYY-MM-DD format. Use the period_ends_on value from list_final_accounts_reports."`
}

// registerGetFinalAccountsReport adds get_final_accounts_report, which returns one report under final_accounts_report.
func registerGetFinalAccountsReport(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_final_accounts_report"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get the FreeAgent final accounts report for the accounting period ending on a date, including filing due date and status.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getFinalAccountsReportInput) (*mcp.CallToolResult, any, error) {
		if err := dates.Validate("period_ends_on", input.PeriodEndsOn); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fafinalaccountsreports.Get(ctx, client, input.PeriodEndsOn)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"final_accounts_report": result}, nil
	})
}
