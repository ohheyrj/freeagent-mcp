package inputs

import (
	"testing"

	"github.com/ohheyrj/go-freeagent"
)

func TestDecimal(t *testing.T) {
	for _, value := range []string{"", "0", "-1.50", "12345678901234567890.123456789"} {
		got, err := Decimal("price", value)
		if err != nil || got.String() != value {
			t.Errorf("Decimal(%q) = %q, %v", value, got, err)
		}
	}
	for _, value := range []string{"01", "1.", ".5", "1e3", "NaN", "1,000"} {
		if _, err := Decimal("price", value); err == nil || err.Error() != "price must be a decimal string" {
			t.Errorf("Decimal(%q): unexpected error %v", value, err)
		}
	}
}

func TestOptionalDecimal(t *testing.T) {
	if got, err := OptionalDecimal("price", nil); got != nil || err != nil {
		t.Errorf("nil input = %v, %v", got, err)
	}
	if got, err := OptionalDecimal("price", new("0")); err != nil || got == nil || *got != "0" {
		t.Errorf("zero input = %v, %v", got, err)
	}
	if _, err := OptionalDecimal("price", new("")); err == nil {
		t.Error("explicit empty decimal was accepted")
	}
}

func TestURLs(t *testing.T) {
	client, err := freeagent.NewClient(freeagent.Config{AccessToken: "test-token"})
	if err != nil {
		t.Fatal(err)
	}
	want := freeagent.DefaultBaseURL + "/projects/42"
	if got, err := URL(client, "project_id", "/projects/", "42"); err != nil || got != want {
		t.Errorf("URL = %q, %v", got, err)
	}
	if got, err := URL(client, "project_id", "/projects/", ""); err != nil || got != "" {
		t.Errorf("empty URL = %q, %v", got, err)
	}
	if got, err := OptionalURL(client, "project_id", "/projects/", new("42")); err != nil || got == nil || *got != want {
		t.Errorf("OptionalURL = %v, %v", got, err)
	}
	if got, err := OptionalURL(client, "project_id", "/projects/", nil); err != nil || got != nil {
		t.Errorf("nil OptionalURL = %v, %v", got, err)
	}
	for _, id := range []string{"", "0", "../users/1"} {
		if _, err := OptionalURL(client, "project_id", "/projects/", &id); err == nil {
			t.Errorf("OptionalURL accepted %q", id)
		}
	}
}
