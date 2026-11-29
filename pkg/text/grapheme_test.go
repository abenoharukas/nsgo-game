package text_test

import (
	"reflect"
	"testing"

	"github.com/nsgo-dev/game/pkg/sprite"
	"github.com/nsgo-dev/game/pkg/text"
)

func TestGraphemeClustersKeepUnicodeSequencesTogether(t *testing.T) {
	got := text.GraphemeClusters("e\u0301👩‍💻🇯🇵")
	want := []string{"e\u0301", "👩‍💻", "🇯🇵"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GraphemeClusters() = %#v, want %#v", got, want)
	}
}

func TestTypewriterRevealsGraphemeClusters(t *testing.T) {
	tw := text.NewTypewriterString("e\u0301👩‍💻!", 10)
	if got, want := tw.TotalCount(), 3; got != want {
		t.Fatalf("TotalCount() = %d, want %d", got, want)
	}
	tw.Update(0.11)
	if got, want := tw.VisibleCount(), 1; got != want {
		t.Fatalf("VisibleCount() after first step = %d, want %d", got, want)
	}
	tw.Update(0.11)
	if got, want := tw.VisibleCount(), 2; got != want {
		t.Fatalf("VisibleCount() after second step = %d, want %d", got, want)
	}
}

func TestRichLayoutReordersRTLLineByClusters(t *testing.T) {
	font := &text.Font{LineHeight: 10, Base: 8, Glyphs: map[rune]text.Glyph{}}
	for _, r := range []rune("abc אבג") {
		font.Glyphs[r] = text.Glyph{ID: r, Frame: sprite.Frame{W: 1, H: 1}, XAdvance: 1}
	}
	layout := text.LayoutRich(font, text.ParseRich("abc אבג"), text.RichOptions{Direction: text.DirectionRTL})
	var got []rune
	for _, p := range layout.Placements {
		got = append(got, p.Rune)
	}
	want := []rune("גבא abc")
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RTL placements = %q, want %q", string(got), string(want))
	}
}
