package dates

import "testing"

func TestValidateEmptyDateReportsRequiredField(t *testing.T) {
	if err := Validate("dated_on", ""); err == nil || err.Error() != "dated_on is required" {
		t.Fatalf("expected %q, got %v", "dated_on is required", err)
	}
}

func TestValidateDatesRejectsReversedRange(t *testing.T) {
	err := ValidateRange("2026-12-05", "2026-12-01")
	if err == nil {
		t.Fatal("expected an error for a reversed date range, got nil")
	}
}

func TestValidateDatesSameDateValid(t *testing.T) {
	err := ValidateRange("2026-12-05", "2026-12-05")
	if err != nil {
		t.Fatalf("expected same-day range to be valid, got %v", err)
	}
}

func TestValidateDatesNoDateValid(t *testing.T) {
	err := ValidateRange("", "")
	if err != nil {
		t.Fatalf("expected no range to be valid, got %v", err)
	}
}

func TestValidateRangeAcceptsEitherEndpointAlone(t *testing.T) {
	for _, endpoints := range [][2]string{{"2026-12-05", ""}, {"", "2026-12-05"}} {
		if err := ValidateRange(endpoints[0], endpoints[1]); err != nil {
			t.Errorf("ValidateRange(%q, %q): %v", endpoints[0], endpoints[1], err)
		}
	}
}

func TestValidateDatesRejectsInvalidToDateWithoutFromDate(t *testing.T) {
	err := ValidateRange("", "2026-02-30")
	if err == nil {
		t.Fatal("expected an error for invalid to_date, got nil")
	}
}

func TestValidateDatesRejectsInvalidFromDate(t *testing.T) {
	err := ValidateRange("2026-02-30", "")
	if err == nil {
		t.Fatal("expected an error for invalid from_date, got nil")
	}
}
