package main

import "testing"

func TestValidateDatesRejectsReversedRange(t *testing.T) {
	err := validateDateRange("2026-12-05", "2026-12-01")
	if err == nil {
		t.Fatal("expected an error for a reversed date range, got nil")
	}
}

func TestValidateDatesSameDateValid(t *testing.T) {
	err := validateDateRange("2026-12-05", "2026-12-05")
	if err != nil {
		t.Fatalf("expected same-day range to be valid, got %v", err)
	}
}

func TestValidateDatesNoDateValid(t *testing.T) {
	err := validateDateRange("", "")
	if err != nil {
		t.Fatalf("expected no range to be valid, got %v", err)
	}
}

func TestValidateDatesRejectsInvalidToDateWithoutFromDate(t *testing.T) {
	err := validateDateRange("", "2026-02-30")
	if err == nil {
		t.Fatal("expected an error for invalid to_date, got nil")
	}
}

func TestValidateDatesRejectsInvalidFromDate(t *testing.T) {
	err := validateDateRange("2026-02-30", "")
	if err == nil {
		t.Fatal("expected an error for invalid from_date, got nil")
	}
}
