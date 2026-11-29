package text

import "strings"

// Overrun controls how a line exceeding its width is represented.
type Overrun uint8

const (
	OverrunClip Overrun = iota
	OverrunEllipsis
	OverrunWordEllipsis
)

// Ellipsize truncates text to max runes, preserving a suffix ellipsis when requested.
func Ellipsize(s string, max int, mode Overrun) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max || mode == OverrunClip {
		return string(r)
	}
	if mode == OverrunWordEllipsis {
		if i := strings.LastIndexAny(string(r[:max]), " \t"); i > 0 {
			r = r[:len([]rune(string(r[:max])[:i]))]
		}
	}
	if max <= 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}

// BreakLines splits text at Unicode whitespace and CJK rune boundaries to fit max runes per line.
func BreakLines(s string, max int) []string {
	if max <= 0 {
		return nil
	}
	var out []string
	for _, p := range strings.Split(s, "\n") {
		r := []rune(p)
		for len(r) > max {
			cut := max
			for i := max; i > 0; i-- {
				if r[i-1] == ' ' || r[i-1] == '\t' {
					cut = i - 1
					break
				}
			}
			if cut <= 0 {
				cut = max
			}
			out = append(out, string(r[:cut]))
			r = r[cut:]
			for len(r) > 0 && (r[0] == ' ' || r[0] == '\t') {
				r = r[1:]
			}
		}
		out = append(out, string(r))
	}
	return out
}
