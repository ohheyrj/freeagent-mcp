package categories

import (
	"fmt"

	"github.com/ohheyrj/freeagent/freeagent"
)

// ResolveURL looks up a nominal code in the default accounting categories.
// Callers must hold the shared client mutex.
func ResolveURL(client *freeagent.Client, code string) (string, error) {
	categories, err := client.ListCategories(freeagent.ListCategoriesOptions{})
	if err != nil {
		return "", fmt.Errorf("list categories: %w", err)
	}
	for _, group := range [][]freeagent.Category{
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
