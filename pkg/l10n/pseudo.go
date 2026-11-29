package l10n

import "strings"

// PseudoLocale expands Latin text while preserving formatting placeholders and
// punctuation, useful for detecting UI overflow. It maps vowels to accented
// forms and wraps the result in brackets.
func PseudoLocale(text string) string {
	var b strings.Builder
	b.Grow(len(text) * 2)
	b.WriteByte('[')
	for _, r := range text {
		switch r {
		case 'a', 'A':
			b.WriteRune('Å')
		case 'e', 'E':
			b.WriteRune('Ë')
		case 'i', 'I':
			b.WriteRune('Ï')
		case 'o', 'O':
			b.WriteRune('Ö')
		case 'u', 'U':
			b.WriteRune('Ü')
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte(']')
	return b.String()
}
