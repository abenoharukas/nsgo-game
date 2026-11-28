package sprite_test

import (
	"github.com/nsgo-dev/game/pkg/sprite"
	"testing"
)

func TestDynamicAtlasPacksAndReusesDeterministically(t *testing.T) {
	a := sprite.NewDynamicAtlas(sprite.DynamicAtlasOptions{PageSize: 8, MaxFrame: 4, Padding: 1})
	_, ok := a.Add("a", 3, 3)
	if !ok {
		t.Fatal("a not packed")
	}
	f2, ok := a.Add("b", 3, 3)
	if !ok || f2.Page != 1 {
		t.Fatalf("b = %+v", f2)
	}
	if !a.Remove("a") || a.Remove("a") {
		t.Fatal("remove semantics")
	}
	if _, ok := a.Add("too-big", 5, 1); ok {
		t.Fatal("oversized frame accepted")
	}
	if got, _ := a.Frame("b"); got != f2 {
		t.Fatalf("frame lookup = %+v", got)
	}
}
