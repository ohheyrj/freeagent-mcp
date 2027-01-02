// Package payroll provides opt-in MCP tools for UK payroll and payment status changes in FreeAgent.
package payroll

import (
	"log/slog"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options controls access to sensitive payroll data and payment status changes.
// The zero value disables all payroll tools.
type Options struct {
	Read             bool
	SetPaymentStatus bool
}

// Register enables payroll reads and payment status changes independently.
// The shared mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	if opts.Read {
		registerListPayroll(server, client, mu)
		registerGetPayroll(server, client, mu)
		registerListPayrollProfiles(server, client, mu)
		slog.Info("MCP read tool enabled", "tool", "list_payroll")
		slog.Info("MCP read tool enabled", "tool", "get_payroll")
		slog.Info("MCP read tool enabled", "tool", "list_payroll_profiles")
	}
	if opts.SetPaymentStatus {
		registerSetPayrollPaymentStatus(server, client, mu)
		slog.Info("MCP write tool enabled", "tool", "set_payroll_payment_status")
	}
}
