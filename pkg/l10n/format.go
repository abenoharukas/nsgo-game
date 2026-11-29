package l10n

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// FormatNumber formats a decimal number with locale grouping and precision.
func FormatNumber(locale string, v float64, decimals int) string {
	if decimals < 0 {
		decimals = 0
	}
	s := strconv.FormatFloat(v, 'f', decimals, 64)
	parts := strings.Split(s, ".")
	sep := ","
	if strings.HasPrefix(locale, "de") || strings.HasPrefix(locale, "es") {
		sep = "."
	}
	if strings.HasPrefix(locale, "fr") {
		sep = " "
	}
	sign := ""
	digits := parts[0]
	if strings.HasPrefix(digits, "-") {
		sign = "-"
		digits = digits[1:]
	}
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + sep + digits[i:]
	}
	out := sign + digits
	if len(parts) > 1 {
		dec := "."
		if strings.HasPrefix(locale, "de") || strings.HasPrefix(locale, "fr") {
			dec = ","
		}
		out += dec + parts[1]
	}
	return out
}

// FormatPercent formats a unit fraction as a localized percentage.
func FormatPercent(locale string, v float64, decimals int) string {
	return FormatNumber(locale, v*100, decimals) + "%"
}

// FormatDuration formats a duration as localized minute/second units.
func FormatDuration(locale string, d time.Duration) string {
	sec := int(d / time.Second)
	m := sec / 60
	sec %= 60
	if strings.HasPrefix(locale, "ja") || strings.HasPrefix(locale, "zh") {
		return fmt.Sprintf("%d分%d秒", m, sec)
	}
	return fmt.Sprintf("%dm %ds", m, sec)
}

// LanguageName returns a language's self display name for common locale tags.
func LanguageName(tag string) string {
	switch tag {
	case "en":
		return "English"
	case "de":
		return "Deutsch"
	case "fr":
		return "Français"
	case "ja":
		return "日本語"
	case "zh-Hans":
		return "简体中文"
	case "ar":
		return "العربية"
	default:
		return tag
	}
}
