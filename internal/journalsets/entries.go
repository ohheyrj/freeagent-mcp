package journalsets

import (
	"fmt"
	"regexp"

	"github.com/ohheyrj/go-freeagent"
	fajournalsets "github.com/ohheyrj/go-freeagent/journalsets"

	"freeagent-mcp/internal/ids"
)

// entryLinks identifies resources associated with an entry. A zero stock quantity
// is distinct from an omitted quantity.
type entryLinks struct {
	CapitalAssetTypeID    string `json:"capital_asset_type_id,omitempty"`
	UserID                string `json:"user_id,omitempty"`
	StockItemID           string `json:"stock_item_id,omitempty" jsonschema:"Numeric stock item ID. Supply stock_altering_quantity for new stock entries."`
	StockAlteringQuantity *int   `json:"stock_altering_quantity,omitempty"`
	PropertyID            string `json:"property_id,omitempty"`
}

// newEntryInput uses decimal strings so the SDK can check the exact balance.
type newEntryInput struct {
	CategoryCode string `json:"category_code" jsonschema:"Nominal code from list_categories, including any leading zeros."`
	DebitValue   string `json:"debit_value" jsonschema:"Signed decimal string. Positive for a debit, negative for a credit."`
	entryLinks
}

// entryChange adds a line without an ID or targets a line within the supplied set.
type entryChange struct {
	JournalEntryID *string `json:"journal_entry_id,omitempty" jsonschema:"Numeric ID at the end of the entry URL returned by get_journal_set. Omit to add a line."`
	Delete         bool    `json:"delete,omitempty" jsonschema:"Remove this entry. Supply only journal_entry_id and delete: true."`
	CategoryCode   *string `json:"category_code,omitempty" jsonschema:"Nominal code from list_categories. Required for a new entry."`
	DebitValue     *string `json:"debit_value,omitempty" jsonschema:"Signed decimal string, positive for a debit or negative for a credit. Required for a new entry."`
	entryLinks
}

var nominalCode = regexp.MustCompile(`^[0-9]+(-[0-9]+)?$`)

// options builds resource URLs against the configured FreeAgent environment.
func (in entryChange) options(client *freeagent.Client, setID string) (fajournalsets.EntryOptions, error) {
	var entry fajournalsets.EntryOptions
	if in.JournalEntryID != nil {
		if err := ids.ValidatePositive("journal_entry_id", *in.JournalEntryID); err != nil {
			return entry, err
		}
		entry.URL = client.ResourceURL("/journal_sets/" + setID + "/journal_entries/" + *in.JournalEntryID)
	}
	if in.Delete {
		if in.JournalEntryID == nil {
			return entry, fmt.Errorf("journal_entry_id is required to delete an entry")
		}
		if in.CategoryCode != nil || in.DebitValue != nil || in.entryLinks != (entryLinks{}) {
			return entry, fmt.Errorf("cannot edit and delete the same journal entry")
		}
		entry.Destroy = true
		return entry, nil
	}
	if in.CategoryCode != nil {
		if !nominalCode.MatchString(*in.CategoryCode) {
			return entry, fmt.Errorf("invalid category_code %q", *in.CategoryCode)
		}
		entry.CategoryURL = client.ResourceURL("/categories/" + *in.CategoryCode)
	}
	if in.DebitValue != nil {
		if *in.DebitValue == "" {
			return entry, fmt.Errorf("debit_value cannot be empty")
		}
		entry.DebitValue = *in.DebitValue
	}
	entry.StockAlteringQuantity = in.StockAlteringQuantity
	for _, link := range []struct {
		field, id, path string
		dest            *string
	}{
		{"user_id", in.UserID, "/users/", &entry.UserURL},
		{"capital_asset_type_id", in.CapitalAssetTypeID, "/capital_asset_types/", &entry.CapitalAssetTypeURL},
		{"property_id", in.PropertyID, "/properties/", &entry.PropertyURL},
		{"stock_item_id", in.StockItemID, "/stock_items/", &entry.StockItemURL},
	} {
		if link.id == "" {
			continue
		}
		if err := ids.ValidatePositive(link.field, link.id); err != nil {
			return entry, err
		}
		*link.dest = client.ResourceURL(link.path + link.id)
	}
	return entry, nil
}
