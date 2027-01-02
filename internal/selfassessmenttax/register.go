// Package selfassessmenttax provides MCP tools for the authenticated user’s Self Assessment and MTD income tax returns.
package selfassessmenttax

import (
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ohheyrj/go-freeagent"
)

// Options controls Self Assessment and MTD payment status changes. The zero value is read-only.
type Options struct {
	SetPaymentStatus    bool // Self Assessment payments
	SetMTDPaymentStatus bool // Making Tax Digital payments
}

// Register adds the Self Assessment and MTD return reads and enabled writes to server.
// The mutex serialises calls to client.
func Register(server *mcp.Server, client *freeagent.Client, mu *sync.Mutex, opts Options) {
	registerGetCurrentUserSelfAssessmentTaxReturn(server, client, mu)
	registerListSelfAssessmentTaxReturns(server, client, mu)
	registerListIncomeTaxReturns(server, client, mu)
	registerListMTDIncomeTaxReturns(server, client, mu)
	registerGetMTDIncomeTaxReturn(server, client, mu)
	if opts.SetPaymentStatus {
		registerSetPaymentStatus(server, client, mu)
	}
	if opts.SetMTDPaymentStatus {
		registerSetMTDPaymentStatus(server, client, mu)
	}
}
