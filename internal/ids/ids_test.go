package ids

import "testing"

func TestValidatePositive(t *testing.T) {
	for _, tc := range []struct {
		value string
		valid bool
	}{
		{"1", true},
		{"18446744073709551615", true},
		{"", false},
		{"0", false},
		{"-1", false},
		{"abc", false},
		{"18446744073709551616", false},
	} {
		err := ValidatePositive("account_id", tc.value)
		if tc.valid {
			if err != nil {
				t.Errorf("ID %q: expected success, got %v", tc.value, err)
			}
		} else if err == nil || err.Error() != "account_id must be a positive numeric ID" {
			t.Errorf("ID %q: expected a field-specific validation error, got %v", tc.value, err)
		}
	}
}
