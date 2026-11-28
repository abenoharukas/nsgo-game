package gameui

import "testing"

func TestRichLabelActivate(t *testing.T) {
	var got string
	r := RichLabel{Markup: "[link=a]A[/link]", OnLink: func(id string) { got = id }}
	r.Parse()
	r.Activate(0)
	if got != "a" {
		t.Fatal(got)
	}
}
