package text_test

import (
	"github.com/nsgo-dev/game/pkg/text"
	"testing"
)

func TestTextEffectsRoundTripValues(t *testing.T) {
	e := text.TextEffects{Outline: 2, Underline: true, Strike: true}
	if e.Outline != 2 || !e.Underline || !e.Strike {
		t.Fatalf("effects=%+v", e)
	}
}
