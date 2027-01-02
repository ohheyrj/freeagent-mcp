// Package salestax provides an MCP tool for looking up EC VAT MOSS rates.
package salestax

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/dates"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	fasalestax "github.com/ohheyrj/go-freeagent/salestax"
)

// Register adds the read-only sales tax rate tool to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	registerListSalesTaxRates(server, client, mu)
}

// listSalesTaxRatesInput selects a place of supply and transaction date.
type listSalesTaxRatesInput struct {
	Country string `json:"country" jsonschema:"Name of the country that is the place of supply, e.g. Austria. Use the country name, not a country code."`
	Date    string `json:"date" jsonschema:"Transaction date in YYYY-MM-DD format."`
}

// registerListSalesTaxRates adds list_sales_tax_rates, which returns rates under sales_tax_rates.
func registerListSalesTaxRates(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "list_sales_tax_rates"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "List EC VAT MOSS sales tax rates and their bands for a country and transaction date. These are not the company's own sales tax settings.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input listSalesTaxRatesInput) (*mcp.CallToolResult, any, error) {
		if err := dates.Validate("date", input.Date); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := fasalestax.List(ctx, client, input.Country, input.Date)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"sales_tax_rates": result}, nil
	})
}
