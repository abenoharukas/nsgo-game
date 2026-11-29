package l10n

import "testing"

func TestTemplateLocale(t *testing.T) {
	if TemplateLocale("de-DE", []string{"en", "de"}) != "de" {
		t.Fatal()
	}
	if TemplateLocale("ja", []string{"en", "ja"}) != "ja" {
		t.Fatal()
	}
}
