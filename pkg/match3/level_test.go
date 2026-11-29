package match3_test

import (
	"github.com/nsgo-dev/game/pkg/match3"
	"testing"
)

func TestParseLevelRejectsBadCellCount(t *testing.T) {
	_, err := match3.ParseLevel([]byte("version: 1\nwidth: 3\nheight: 3\nmoves: 10\ngoal: 3\ncells: [1, 2]"))
	if err == nil {
		t.Fatal("bad level accepted")
	}
}

func TestParseLevelRejectsOverflowingDimensions(t *testing.T) {
	_, err := match3.ParseLevel([]byte("version: 1\nwidth: 9223372036854775807\nheight: 3\nmoves: 10\ngoal: 3\ncells: []"))
	if err == nil {
		t.Fatal("overflowing dimensions accepted")
	}
}
