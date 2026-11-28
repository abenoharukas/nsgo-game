package gameui_test

import (
	"github.com/nsgo-dev/game/pkg/gameui"
	"testing"
)

func TestNormalizeTextInput(t *testing.T) {
	got := gameui.NormalizeTextInput("a\n界b", gameui.TextInputOptions{MaxLength: 3, PrintableOnly: true})
	if got != "a界b" {
		t.Fatalf("got %q", got)
	}
}
