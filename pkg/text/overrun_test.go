package text

import "testing"

func TestEllipsizeAndBreakLines(t *testing.T) {
	if got := Ellipsize("abcdef", 4, OverrunEllipsis); got != "abc…" {
		t.Fatal(got)
	}
	lines := BreakLines("one two three", 8)
	if len(lines) != 2 || lines[0] != "one two" {
		t.Fatal(lines)
	}
}
