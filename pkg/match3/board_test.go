package match3_test

import (
	"github.com/nsgo-dev/game/pkg/match3"
	"testing"
)

func TestMatchesAndSwap(t *testing.T) {
	b := match3.New(3, 3, []int{1, 2, 1, 2, 1, 2, 3, 3, 3})
	if got := b.Matches(); len(got) != 3 {
		t.Fatalf("matches=%v", got)
	}
	c := match3.New(3, 3, []int{1, 2, 1, 1, 2, 1, 2, 2, 3})
	if !c.Swap(match3.Point{X: 2, Y: 1}, match3.Point{X: 2, Y: 2}) {
		t.Fatal("swap should make match")
	}
}
