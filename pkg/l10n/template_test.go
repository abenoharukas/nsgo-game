package l10n

import "testing"

func TestTemplateLocale(t *testing.T) {
	if TemplateLocale("de-DE", []string{"en", "de"}) != "de" {
		t.Fatal()
	}
	if TemplateLocale("zh-Hans-CN", []string{"en", "zh"}) != "zh" {
		t.Fatal()
	}
	if TemplateLocale("DE_de", []string{"en", "de"}) != "de" {
		t.Fatal()
	}
	if TemplateLocale("ja", []string{"en", "ja"}) != "ja" {
		t.Fatal()
	}
}
