package deck_test

import (
	"github.com/nsgo-dev/game/pkg/cards/deck"
	"testing"
)

func TestDrawReshufflesAndEndTurnKeywords(t *testing.T) {
	d := deck.New([]deck.Card{{ID: "a"}, {ID: "b"}, {ID: "e", Keywords: map[string]bool{"ethereal": true}}, {ID: "r", Keywords: map[string]bool{"retain": true}}}, 7, 4)
	d.Draw(4)
	d.EndTurn()
	if len(d.Hand()) != 1 || d.Hand()[0].ID != "r" {
		t.Fatalf("hand=%v", d.Hand())
	}
	d.Draw(4)
	draw, discard, ex := d.Piles()
	_ = draw
	if len(discard) != 0 || len(ex) != 1 {
		t.Fatalf("piles %d %d %d", len(draw), len(discard), len(ex))
	}
}
func TestSameSeedDrawsSameHand(t *testing.T) {
	cards := []deck.Card{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	a, b := deck.New(cards, 9, 3), deck.New(cards, 9, 3)
	if a.Draw(3)[0].ID != b.Draw(3)[0].ID {
		t.Fatal("seed changed draw")
	}
}
