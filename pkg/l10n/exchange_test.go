package l10n

import (
	"bytes"
	"testing"
)

func TestCSVExchangeAndPlaceholders(t *testing.T) {
	rows := map[string]map[string]string{"b": {"en": "B", "ja": "ビー"}, "a": {"en": "A", "ja": "エー"}}
	var b bytes.Buffer
	if err := ExportCSV(&b, []string{"en", "ja"}, rows); err != nil {
		t.Fatal(err)
	}
	_, got, err := ImportCSV(&b)
	if err != nil || got["a"]["ja"] != "エー" {
		t.Fatal(err, got)
	}
	if err := ValidatePlaceholders("Gold {n}", "Or {n}"); err != nil {
		t.Fatal(err)
	}
}
