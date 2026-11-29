package l10n

// TemplateLocale resolves a device language tag to a catalog locale with deterministic fallback.
func TemplateLocale(tag string, available []string) string {
	for _, a := range available {
		if a == tag {
			return a
		}
	}
	for _, a := range available {
		for len(tag) > 0 && tag[len(tag)-1] != '-' {
			tag = tag[:len(tag)-1]
		}
		if len(tag) > 0 && a == tag[:len(tag)-1] {
			return a
		}
	}
	if len(available) > 0 {
		return available[0]
	}
	return "en"
}
