// Package salestaxperiods provides MCP tools for reading FreeAgent sales tax periods.
package salestaxperiods

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fasalestaxperiods "github.com/ohheyrj/go-freeagent/salestaxperiods"
)

// Register adds the read-only sales tax period tools to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListSalesTaxPeriods(server, client, mu)
	registerGetSalesTaxPeriod(server, client, mu)
}

// registerListSalesTaxPeriods adds list_sales_tax_periods, which returns all pages under sales_tax_periods.
func registerListSalesTaxPeriods(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_sales_tax_periods"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List the company's FreeAgent sales tax periods, each giving the registration status and rates that apply from its effective date. US and Universal companies only; requires Estimates & Invoices access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		mu.Lock()
		defer mu.Unlock()

		result, err := fasalestaxperiods.List(ctx, client)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"sales_tax_periods": result}, nil
	})
}

// getSalesTaxPeriodInput identifies a sales tax period by its numeric ID, not its full URL.
type getSalesTaxPeriodInput struct {
	SalesTaxPeriodID string `json:"sales_tax_period_id" jsonschema:"Numeric ID from the sales tax period URL returned by list_sales_tax_periods. For example, use 42 for /sales_tax_periods/42."`
}

// registerGetSalesTaxPeriod adds get_sales_tax_period, which returns one period under sales_tax_period.
func registerGetSalesTaxPeriod(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_sales_tax_period"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent sales tax period by ID. US and Universal companies only; requires Estimates & Invoices access.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getSalesTaxPeriodInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("sales_tax_period_id", input.SalesTaxPeriodID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fasalestaxperiods.Get(ctx, client, input.SalesTaxPeriodID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"sales_tax_period": result}, nil
	})
}
