package gameui

import "unicode/utf8"

// KeyboardKind hints at the native keyboard requested by a text field.
type KeyboardKind uint8

const (
	KeyboardText KeyboardKind = iota
	KeyboardNumber
	KeyboardEmail
	KeyboardURL
	KeyboardASCII
)

// TextInputOptions describes portable validation before a native input bridge applies text.
type TextInputOptions struct {
	MaxLength     int
	PrintableOnly bool
	Secret        bool
	Keyboard      KeyboardKind
}

// NormalizeTextInput filters invalid UTF-8, optional control characters and a maximum rune length.
func NormalizeTextInput(text string, options TextInputOptions) string {
	if !utf8.ValidString(text) {
		text = string([]rune(text))
	}
	out := []rune(text)
	write := 0
	for _, r := range out {
		if options.PrintableOnly && (r < 0x20 || r == 0x7f) {
			continue
		}
		out[write] = r
		write++
	}
	out = out[:write]
	if options.MaxLength > 0 && len(out) > options.MaxLength {
		out = out[:options.MaxLength]
	}
	return string(out)
}
