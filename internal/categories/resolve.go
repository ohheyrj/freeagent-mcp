package categories

import (
	"context"
	"fmt"

	"github.com/ohheyrj/go-freeagent"
	facategories "github.com/ohheyrj/go-freeagent/categories"
)

// ResolveURL looks up a nominal code in the default accounting categories.
// Callers must hold the shared client mutex.
func ResolveURL(ctx context.Context, client *freeagent.Client, code string) (string, error) {
	categories, err := facategories.List(ctx, client, facategories.ListOptions{})
	if err != nil {
		return "", fmt.Errorf("list categories: %w", err)
	}
	for _, group := range [][]facategories.Category{
		categories.AdminExpenses, categories.CostOfSales, categories.Income, categories.General,
	} {
		for _, category := range group {
			if category.NominalCode == code && category.URL != "" {
				return category.URL, nil
			}
		}
	}
	return "", fmt.Errorf("no category URL found for nominal code %q", code)
}
