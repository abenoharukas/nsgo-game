package placement_test

import (
	"github.com/nsgo-dev/game/pkg/placement"
	"testing"
)

func TestRotatedFootprintAndOccupancy(t *testing.T) {
	f := placement.Footprint{ID: "L", Cells: []placement.Cell{{0, 0}, {0, 1}, {1, 0}}}
	g := placement.New[string](3, 3)
	if err := g.Place(placement.Rotate(f, 1), placement.Cell{1, 1}, "house"); err != nil {
		t.Fatal(err)
	}
	if _, ok := g.At(placement.Cell{1, 1}); !ok {
		t.Fatal("placed cell missing")
	}
	if err := g.Place(f, placement.Cell{1, 1}, "other"); err == nil {
		t.Fatal("overlap accepted")
	}
}
