package l10n

// TemplateLocale resolves a device language tag to a catalog locale with deterministic fallback.
func TemplateLocale(tag string, available []string) string {
	candidate := NormalizeLocale(tag)
	for candidate != "" {
		for _, a := range available {
			if NormalizeLocale(a) == candidate {
				return a
			}
		}
		cut := -1
		for i := len(candidate) - 1; i >= 0; i-- {
			if candidate[i] == '-' {
				cut = i
				break
			}
		}
		if cut < 0 {
			break
		}
		candidate = candidate[:cut]
	}
	if len(available) > 0 {
		return available[0]
	}
	return "en"
}
