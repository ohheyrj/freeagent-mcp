package expenses

import (
	"context"
	"log/slog"
	"sync"

	"freeagent-mcp/internal/ids"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
	faexpenses "github.com/ohheyrj/go-freeagent/expenses"
)

// getExpenseInput identifies an expense by its numeric ID, not its full URL.
type getExpenseInput struct {
	ExpenseID string `json:"expense_id" jsonschema:"Numeric ID from the end of the expense URL. For example, use 42 for /expenses/42."`
}

// registerGetExpense adds the read-only get_expense tool to server.
// It returns the expense under the "expense" key, including attachment
// metadata when available, without downloading the attached file.
func registerGetExpense(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex) {
	const toolName = "get_expense"
	mcp.AddTool(server, &mcp.Tool{
		Name:        toolName,
		Description: "Get a FreeAgent expense by ID, including attachment metadata when available.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input getExpenseInput) (*mcp.CallToolResult, any, error) {
		if err := ids.ValidatePositive("expense_id", input.ExpenseID); err != nil {
			return nil, nil, err
		}

		mu.Lock()
		defer mu.Unlock()

		result, err := faexpenses.Get(ctx, client, input.ExpenseID)
		if err != nil {
			return nil, nil, err
		}
		slog.Info("MCP tool call finished", "tool", toolName, "outcome", "success")

		return nil, map[string]any{"expense": result}, nil
	})
}
