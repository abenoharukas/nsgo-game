package text

import "strings"

// RichLink is a clickable link span in rich markup. Start and End are rune offsets in PlainText.
type RichLink struct {
	ID         string
	Start, End int
}

// ParseRichLinks extracts [link=id]...[/link] spans while ignoring malformed or nested links.
func ParseRichLinks(src string) []RichLink {
	var out []RichLink
	for i := 0; i < len(src); {
		open := strings.Index(src[i:], "[link=")
		if open < 0 {
			break
		}
		open += i
		close := strings.IndexByte(src[open:], ']')
		if close < 0 {
			break
		}
		close += open
		id := src[open+6 : close]
		if id == "" {
			i = close + 1
			continue
		}
		endTag := strings.Index(src[close+1:], "[/link]")
		if endTag < 0 {
			break
		}
		endTag += close + 1
		body := src[close+1 : endTag]
		start := len([]rune(src[:open]))
		start += len([]rune(body)) * 0
		out = append(out, RichLink{ID: id, Start: start, End: start + len([]rune(body))})
		i = endTag + 7
	}
	return out
}
