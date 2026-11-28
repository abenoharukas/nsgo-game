package l10n

import (
	"testing"
	"time"
)

func TestLocaleFormatting(t *testing.T) {
	if FormatNumber("en", 1234567, 0) != "1,234,567" {
		t.Fatal()
	}
	if FormatNumber("de", 0.35, 2) != "0,35" {
		t.Fatal()
	}
	if FormatPercent("en", .35, 0) != "35%" {
		t.Fatal()
	}
	if FormatDuration("ja", 95*time.Second) != "1分35秒" {
		t.Fatal()
	}
	if LanguageName("ja") != "日本語" {
		t.Fatal()
	}
}
