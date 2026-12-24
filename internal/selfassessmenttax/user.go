package selfassessmenttax

import (
	"context"

	"github.com/ohheyrj/go-freeagent"
	"github.com/ohheyrj/go-freeagent/tax"
	"github.com/ohheyrj/go-freeagent/users"
)

// listCurrentReturns lists the authenticated user's Self Assessment returns.
func listCurrentReturns(ctx context.Context, client *freeagent.Client) ([]tax.SelfAssessmentReturn, error) {
	id, err := users.CurrentID(ctx, client)
	if err != nil {
		return nil, err
	}
	return tax.ListSelfAssessmentReturns(ctx, client, id)
}

// getCurrentReturn fetches one Self Assessment return for the authenticated user.
func getCurrentReturn(ctx context.Context, client *freeagent.Client, periodEndsOn string) (tax.SelfAssessmentReturn, error) {
	id, err := users.CurrentID(ctx, client)
	if err != nil {
		return tax.SelfAssessmentReturn{}, err
	}
	return tax.GetSelfAssessmentReturn(ctx, client, id, periodEndsOn)
}
