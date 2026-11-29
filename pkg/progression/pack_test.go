package progression_test

import (
	"github.com/nsgo-dev/game/pkg/progression"
	"testing"
)

func TestPackRoundTripAndUnlocks(t *testing.T) {
	p := progression.Pack{Version: 1, Levels: []progression.Level{{ID: "one", Stars: 3}, {ID: "two", Stars: 3, UnlockAt: 2}}}
	b, err := progression.Encode(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := progression.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Unlocked("one", 0) || got.Unlocked("two", 1) || !got.Unlocked("two", 2) {
		t.Fatal("unlock thresholds are wrong")
	}
}

func TestPackRejectsInvalidLevel(t *testing.T) {
	_, err := progression.Parse([]byte("version: 1\nlevels:\n- id: one\n  stars: 4\n"))
	if err == nil {
		t.Fatal("invalid stars were accepted")
	}
}

func TestPackRejectsWhitespaceIDs(t *testing.T) {
	pack := progression.Pack{Version: 1, Levels: []progression.Level{{ID: " level-1", Stars: 1}}}
	if err := pack.Validate(); err == nil {
		t.Fatal("Validate accepted a level ID with surrounding whitespace")
	}
}
