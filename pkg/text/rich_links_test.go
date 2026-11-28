package text

import "testing"

func TestParseRichLinks(t *testing.T) {
	got := ParseRichLinks("See [link=codex.burn]Burn[/link] now")
	if len(got) != 1 || got[0].ID != "codex.burn" || got[0].Start != 4 || got[0].End != 8 {
		t.Fatalf("%+v", got)
	}
}
